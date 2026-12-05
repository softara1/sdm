// Package mediapage turns a video page address (a YouTube watch page, a
// Facebook video, and similar pages supported by yt-dlp) into a direct file
// address the Munazzil engine can download. It shells out to the yt-dlp
// binary shipped next to the app; it never downloads anything itself.
//
// Honest limits, also written in the user guide:
//   - Only single-file (progressive) formats are queued, so the picture
//     tops out where the site still offers one file with sound (on YouTube
//     usually 720p, sometimes only 360p). Higher resolutions come as
//     separate video and audio files that need ffmpeg to merge; those are
//     refused with a clear message instead of silently saving a silent
//     video.
//   - Sites change their players often; resolution can break until yt-dlp
//     catches up. Protected/DRM video is never touched.
//   - What is downloaded is the page the user is watching; the site's own
//     terms still apply to what they may save.
//
// © Sudan Net Team (فريق سودان نت). Independent code, no ads, no tracking.
package mediapage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Quality names the choices the browser badge offers.
const (
	QualityBest  = "best" // best single file up to 720p
	Quality720   = "720"
	Quality480   = "480"
	Quality360   = "360"
	QualityAudio = "audio" // sound track only
)

// ValidQuality reports whether q is one of the badge's choices.
func ValidQuality(q string) bool {
	switch q {
	case QualityBest, Quality720, Quality480, Quality360, QualityAudio:
		return true
	}
	return false
}

// Expr maps a quality choice to a yt-dlp format selector. Video selectors
// insist on a single file that carries its own sound (acodec!=none), so the
// engine's plain HTTP download always yields a watchable file. The final
// "best" fallback keeps very small/old videos reachable.
func Expr(q string) (string, error) {
	switch q {
	case QualityAudio:
		return "bestaudio[ext=m4a]/bestaudio", nil
	case Quality720:
		return "best[height<=720][acodec!=none][vcodec!=none]/best[acodec!=none][vcodec!=none]/best", nil
	case Quality480:
		return "best[height<=480][acodec!=none][vcodec!=none]/best[acodec!=none][vcodec!=none]/best", nil
	case Quality360:
		return "best[height<=360][acodec!=none][vcodec!=none]/best[acodec!=none][vcodec!=none]/best", nil
	case QualityBest:
		return "best[height<=720][acodec!=none][vcodec!=none]/best[acodec!=none][vcodec!=none]/best", nil
	}
	return "", errors.New("unknown_quality")
}

// Result is what Resolve learned: the direct file address plus a clean
// file name built from the video title. AudioURL is set when the site
// serves picture and sound as two files; the engine downloads both and
// FFmpeg merges them, the way the classic managers handle high quality.
type Result struct {
	URL      string // direct file address for the engine (video, or the single file)
	AudioURL string // separate sound track to merge, empty for single-file results
	Filename string // "<title>.<ext>", scrubbed for Windows
	Title    string
	Ext      string
}

// FindTool locates the yt-dlp binary. The MNZ_YTDLP environment variable
// wins (used by the CI end-to-end test with a stub); otherwise the binary
// is expected next to the app executable as yt-dlp.exe or in a bin/
// subfolder, which is how the package zip lays it out.
func FindTool() string {
	if p := strings.TrimSpace(os.Getenv("MNZ_YTDLP")); p != "" {
		return p
	}
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	dir := filepath.Dir(exe)
	name := "yt-dlp"
	if strings.HasSuffix(strings.ToLower(exe), ".exe") {
		name = "yt-dlp.exe"
	}
	for _, cand := range []string{filepath.Join(dir, name), filepath.Join(dir, "bin", name)} {
		if st, err := os.Stat(cand); err == nil && !st.IsDir() {
			return cand
		}
	}
	return ""
}

// info is the slice of yt-dlp's -J output this package reads.
type info struct {
	Title string `json:"title"`
	Ext   string `json:"ext"`
	URL   string `json:"url"`
	// RequestedFormats is set when the selector picked separate video and
	// audio files that must be merged; there is then no single URL.
	RequestedFormats []struct {
		URL    string `json:"url"`
		Vcodec string `json:"vcodec"`
		Acodec string `json:"acodec"`
	} `json:"requested_formats"`
}

// parseInfo turns yt-dlp's JSON dump into a Result. Exposed for tests.
func parseInfo(raw []byte) (Result, error) {
	var in info
	if err := json.Unmarshal(raw, &in); err != nil {
		return Result{}, fmt.Errorf("tool_output_unreadable")
	}
	if in.URL == "" {
		// Two files, picture plus sound: hand both to the engine for the
		// download-then-merge path instead of refusing the quality.
		var vURL, aURL string
		for _, rf := range in.RequestedFormats {
			noV := rf.Vcodec == "" || rf.Vcodec == "none"
			noA := rf.Acodec == "" || rf.Acodec == "none"
			switch {
			case noV && !noA:
				aURL = rf.URL
			case noA && !noV:
				vURL = rf.URL
			}
		}
		if vURL == "" || aURL == "" {
			return Result{}, fmt.Errorf("no_direct_url")
		}
		if !strings.HasPrefix(vURL, "http") || !strings.HasPrefix(aURL, "http") {
			return Result{}, fmt.Errorf("no_direct_url")
		}
		title := strings.TrimSpace(in.Title)
		if title == "" {
			title = "video"
		}
		ext := strings.ToLower(strings.TrimSpace(in.Ext))
		if ext == "" || len(ext) > 5 || strings.ContainsAny(ext, `/\ .`) {
			ext = "mp4"
		}
		return Result{URL: vURL, AudioURL: aURL, Title: title, Ext: ext,
			Filename: SanitizeName(title) + "." + ext}, nil
	}
	if !strings.HasPrefix(in.URL, "http://") && !strings.HasPrefix(in.URL, "https://") {
		return Result{}, fmt.Errorf("no_direct_url")
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		title = "video"
	}
	ext := strings.ToLower(strings.TrimSpace(in.Ext))
	if ext == "" || len(ext) > 5 || strings.ContainsAny(ext, `/\ .`) {
		ext = "mp4"
	}
	return Result{URL: in.URL, Title: title, Ext: ext, Filename: SanitizeName(title) + "." + ext}, nil
}

// SanitizeName makes a video title safe as a Windows file name: no path
// separators, no control characters, no trailing dots or spaces, capped in
// length. The engine applies its own scrubbing on top; this keeps titles
// readable.
func SanitizeName(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r < 0x20:
			b.WriteByte(' ')
		case strings.ContainsRune(`<>:"/\|?*`, r):
			b.WriteByte(' ')
		default:
			b.WriteRune(r)
		}
	}
	out := strings.Join(strings.Fields(b.String()), " ")
	out = strings.TrimRight(out, ". ")
	const max = 150
	if len(out) > max {
		out = strings.TrimRight(out[:max], ". ")
	}
	if out == "" {
		out = "video"
	}
	return out
}

// Resolve asks yt-dlp for the direct address of a video page. toolPath
// empty means the binary was not found. The context is capped inside at
// four minutes so a stuck site cannot hold the bridge handler forever.
func Resolve(ctx context.Context, toolPath, pageURL, quality string) (Result, error) {
	if toolPath == "" {
		return Result{}, fmt.Errorf("tool_missing")
	}
	expr, err := Expr(quality)
	if err != nil {
		return Result{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	return withCookies(ctx, func(extra ...string) (Result, error) {
		args := append(extra, "-J", "-f", expr, "--", pageURL)
		out, err := runDump(ctx, toolPath, args...)
		if err != nil {
			return Result{}, err
		}
		return parseInfo(out)
	})
}

// lastErrorLine returns the last ERROR line yt-dlp printed (or its last
// line), trimmed for logs and the popup.
func lastErrorLine(stderr string) string {
	msg := ""
	for _, ln := range strings.Split(strings.ReplaceAll(stderr, "\r", ""), "\n") {
		ln = strings.TrimSpace(ln)
		if strings.HasPrefix(ln, "ERROR:") {
			msg = ln
		}
	}
	if msg == "" {
		t := strings.TrimSpace(stderr)
		if i := strings.LastIndex(t, "\n"); i >= 0 {
			t = t[i+1:]
		}
		msg = t
	}
	if len(msg) > 400 {
		msg = msg[:400]
	}
	return msg
}

// NeedsSignIn reports a yt-dlp message that asks for a signed-in browser.
func NeedsSignIn(msg string) bool {
	l := strings.ToLower(msg)
	return strings.Contains(l, "sign in") || strings.Contains(l, "not a bot") ||
		strings.Contains(l, "confirm you") || strings.Contains(l, "cookies")
}

// FindJSRuntime finds the QuickJS binary shipped beside yt-dlp (qjs.exe).
func FindJSRuntime(toolPath string) string {
	dir := filepath.Dir(toolPath)
	for _, n := range []string{"qjs.exe", "qjs"} {
		for _, d := range []string{dir, filepath.Join(dir, "bin")} {
			c := filepath.Join(d, n)
			if st, err := os.Stat(c); err == nil && !st.IsDir() {
				return c
			}
		}
	}
	return ""
}
