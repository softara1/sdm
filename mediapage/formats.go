package mediapage

// Format listing for the video-page panel: the same yt-dlp -J dump Resolve
// uses, but read for its full formats table so the browser badge can show
// every available quality like the classic download managers do.
//
// The single-file rule still applies: rows that are one complete file
// (progressive video, or audio-only) are downloadable; video-only rows
// (no sound track) need merging with ffmpeg, which is not bundled, so they
// are listed but flagged Merge for the panel to grey out.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"time"
)

// Format is one row of a page's format list.
type Format struct {
	ID     string  // yt-dlp format_id, sent back when the row is picked
	Ext    string  // mp4, ts, webm, m4a...
	Height int     // video height in pixels; 0 for audio-only
	Tbr    float64 // total bitrate, kbps (0 unknown)
	Size   int64   // bytes, 0 unknown
	Audio  bool    // audio-only file (downloadable as-is)
	Merge  bool    // video-only: has no sound track, needs ffmpeg to merge
}

// ListResult is the panel's answer: the page title and its formats, best
// video first, audio rows last.
type ListResult struct {
	Title   string
	Formats []Format
}

// formatsInfo is the slice of yt-dlp's -J output ListFormats reads.
type formatsInfo struct {
	Title   string `json:"title"`
	Formats []struct {
		ID     string  `json:"format_id"`
		Ext    string  `json:"ext"`
		Vcodec string  `json:"vcodec"`
		Acodec string  `json:"acodec"`
		Height int     `json:"height"`
		Tbr    float64 `json:"tbr"`
		Size   int64   `json:"filesize"`
		SizeAp int64   `json:"filesize_approx"`
	} `json:"formats"`
}

// parseFormats turns yt-dlp's JSON dump into a ListResult. Exposed for tests.
func parseFormats(raw []byte) (ListResult, error) {
	var in formatsInfo
	if err := json.Unmarshal(raw, &in); err != nil {
		return ListResult{}, fmt.Errorf("tool_output_unreadable")
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		title = "video"
	}
	// One row per (kind, ext, height): sites list the same quality under
	// several codec variants; keep the highest-bitrate one, like the
	// classic manager's one row per quality per type.
	best := map[string]Format{}
	for _, f := range in.Formats {
		ext := strings.ToLower(strings.TrimSpace(f.Ext))
		if ext == "" || ext == "mhtml" || len(ext) > 5 {
			continue // storyboards and junk
		}
		noV := f.Vcodec == "" || f.Vcodec == "none"
		noA := f.Acodec == "" || f.Acodec == "none"
		if noV && noA {
			continue
		}
		row := Format{ID: f.ID, Ext: ext, Height: f.Height, Tbr: f.Tbr, Audio: noV, Merge: !noV && noA}
		if f.Size > 0 {
			row.Size = f.Size
		} else {
			row.Size = f.SizeAp
		}
		key := fmt.Sprintf("%v|%s|%d", row.Audio, ext, f.Height)
		if cur, ok := best[key]; !ok || row.Tbr > cur.Tbr {
			best[key] = row
		}
	}
	rows := make([]Format, 0, len(best))
	for _, r := range best {
		rows = append(rows, r)
	}
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.Audio != b.Audio {
			return !a.Audio // videos before audio
		}
		if a.Height != b.Height {
			return a.Height > b.Height
		}
		if a.Tbr != b.Tbr {
			return a.Tbr > b.Tbr
		}
		return a.Ext < b.Ext
	})
	const maxRows = 16
	if len(rows) > maxRows {
		rows = rows[:maxRows]
	}
	if len(rows) == 0 {
		return ListResult{}, fmt.Errorf("no_formats")
	}
	return ListResult{Title: title, Formats: rows}, nil
}

// toolArgs are the shared yt-dlp flags (network patience, JS runtime for
// player challenges).
func toolArgs(toolPath string) []string {
	base := []string{
		"--no-playlist", "--no-warnings",
		"--socket-timeout", "20", "--retries", "2",
	}
	if rt := FindJSRuntime(toolPath); rt != "" {
		base = append(base, "--js-runtimes", "quickjs:"+rt, "--remote-components", "ejs:github")
	}
	return base
}

// runDump runs yt-dlp -J with the given extra args and returns stdout.
func runDump(ctx context.Context, toolPath string, extra ...string) ([]byte, error) {
	args := append(toolArgs(toolPath), extra...)
	cmd := exec.CommandContext(ctx, toolPath, args...)
	hideConsole(cmd)
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return nil, fmt.Errorf("tool_failed: %s", lastErrorLine(string(ee.Stderr)))
		}
		return nil, fmt.Errorf("tool_failed: %v", err)
	}
	return out, nil
}

// withCookies retries fn borrowing the cookies of a browser the user
// already uses when the site first answers with a sign-in demand.
func withCookies(ctx context.Context, fn func(extra ...string) (Result, error)) (Result, error) {
	res, err := fn()
	if err == nil || !NeedsSignIn(err.Error()) {
		return res, err
	}
	firstErr := err
	for _, br := range []string{"edge", "chrome", "firefox", "brave"} {
		if ctx.Err() != nil {
			break
		}
		if r2, e2 := fn("--cookies-from-browser", br); e2 == nil {
			return r2, nil
		}
	}
	return Result{}, firstErr
}

// ListFormats asks yt-dlp for every format a page offers. The context is
// capped inside at two minutes so a stuck site cannot hold the bridge
// handler forever.
func ListFormats(ctx context.Context, toolPath, pageURL string) (ListResult, error) {
	if toolPath == "" {
		return ListResult{}, fmt.Errorf("tool_missing")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	out, err := runDump(ctx, toolPath, "-J", "--", pageURL)
	if err != nil {
		return ListResult{}, err
	}
	return parseFormats(out)
}

// validFormatID: yt-dlp ids are short tokens of letters, digits, dash,
// underscore and dot.
func validFormatID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, r := range id {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '-', r == '_', r == '.':
		default:
			return false
		}
	}
	return true
}

// ResolveFormat resolves one chosen format id (a panel row) to the direct
// file address. Single-file rows yield their file; a video-only row that
// slipped through answers needs_merge.
func ResolveFormat(ctx context.Context, toolPath, pageURL, formatID string) (Result, error) {
	if toolPath == "" {
		return Result{}, fmt.Errorf("tool_missing")
	}
	if !validFormatID(formatID) {
		return Result{}, errors.New("unknown_format")
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	return withCookies(ctx, func(extra ...string) (Result, error) {
		args := append(extra, "-J", "-f", formatID, "--", pageURL)
		out, err := runDump(ctx, toolPath, args...)
		if err != nil {
			return Result{}, err
		}
		return parseInfo(out)
	})
}
