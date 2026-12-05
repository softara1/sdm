package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"munazzil/bridge"
	"munazzil/mediapage"
	"munazzil/toolfetch"
)

// ensureVideoTool returns the yt-dlp binary, fetching it from its official
// release with checksum verification on first use. p may be nil (badge
// paths without a popup); with a popup its window shows fetch progress.
func (u *UI) ensureVideoTool(p *Popup) string {
	if t := mediapage.FindTool(); t != "" {
		return t
	}
	if u.mgr == nil {
		return ""
	}
	cfg := u.mgr.ConfigDir()
	tool := toolfetch.YtDlp()
	if t := toolfetch.Cached(cfg, tool); t != "" {
		return t
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	if p != nil {
		p.mu.Lock()
		p.toolFetch = true
		p.toolDone, p.toolTotal = 0, -1
		p.mu.Unlock()
		p.poke()
	}
	path, err := toolfetch.Ensure(ctx, cfg, tool, func(done, total int64) {
		if p == nil {
			return
		}
		p.mu.Lock()
		p.toolDone, p.toolTotal = done, total
		p.mu.Unlock()
		p.poke()
	})
	if p != nil {
		p.mu.Lock()
		p.toolFetch = false
		p.mu.Unlock()
		p.poke()
	}
	if err != nil {
		u.logMediaError("", "toolfetch", err)
		return ""
	}
	// The QuickJS runtime rides along best-effort: it unlocks player
	// challenges on some sites, but a failure must never block video.
	if toolfetch.Cached(cfg, toolfetch.QJS()) == "" {
		if _, qerr := toolfetch.Ensure(ctx, cfg, toolfetch.QJS(), nil); qerr != nil {
			u.logMediaError("", "toolfetch-qjs", qerr)
		}
	}
	return path
}

// addMediaPage backs the bridge's /api/add-media endpoint: the browser
// badge sent a video page address (YouTube and similar). The bundled yt-dlp
// resolves it to one direct file, which is queued like any other download
// (autostart off, the user starts it from the queue). Failures go to
// media-error.log in the config folder so a user can send that file back,
// and travel to the badge as a short error key it can show.
func (u *UI) addMediaPage(ctx context.Context, pageURL, quality, format, referrer string) error {
	if u.mgr == nil {
		return fmt.Errorf("engine unavailable")
	}
	if u.popupHost != nil && os.Getenv("MNZ_NO_POPUP") != "1" {
		u.OpenMediaPopup(pageURL, quality, format)
		return nil
	}
	tool := u.ensureVideoTool(nil)
	if tool == "" {
		u.logMediaError(pageURL, quality, fmt.Errorf("tool_missing"))
		return fmt.Errorf("tool_missing")
	}
	var res mediapage.Result
	var err error
	if format != "" {
		res, err = mediapage.ResolveFormat(ctx, tool, pageURL, format)
	} else {
		res, err = mediapage.Resolve(ctx, tool, pageURL, quality)
	}
	if err != nil {
		u.logMediaError(pageURL, quality, err)
		return err
	}
	// No second probe of the resolved address: it is fresh from yt-dlp and
	// signed, and a probe can be refused where the real download succeeds.
	if _, err := u.mgr.AddDirectPair(ctx, res.URL, res.AudioURL, "", res.Filename); err != nil {
		u.logMediaError(pageURL, quality, err)
		return err
	}
	if u.inv != nil {
		u.inv()
	}
	return nil
}

// logMediaError appends one line to media-error.log next to settings.json.
// Best effort: a logging failure never masks the real error.
func (u *UI) logMediaError(pageURL, quality string, err error) {
	if u.mgr == nil {
		return
	}
	p := filepath.Join(u.mgr.ConfigDir(), "media-error.log")
	f, ferr := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if ferr != nil {
		return
	}
	defer f.Close()
	line := fmt.Sprintf("%s quality=%s url=%s error=%v\n",
		time.Now().Format(time.RFC3339), quality, pageURL, err)
	if len(line) > 1500 {
		line = line[:1500] + "\n"
	}
	_, _ = f.WriteString(strings.ReplaceAll(line, "\n\n", "\n"))
}

// listMediaPage backs the bridge's /api/list-media endpoint: the badge
// asked which formats its page offers, for the IDM-style panel. Rows are
// raw facts (ext, height, bitrate); the extension renders them in the
// app's language, which is why Lang travels with the answer.
func (u *UI) listMediaPage(ctx context.Context, pageURL string) (bridge.ListMediaResult, error) {
	tool := u.ensureVideoTool(nil)
	if tool == "" {
		err := fmt.Errorf("tool_missing")
		u.logMediaError(pageURL, "list", err)
		return bridge.ListMediaResult{}, err
	}
	res, err := mediapage.ListFormats(ctx, tool, pageURL)
	if err != nil {
		u.logMediaError(pageURL, "list", err)
		return bridge.ListMediaResult{}, err
	}
	out := bridge.ListMediaResult{Lang: u.Lang, Title: res.Title}
	for _, f := range res.Formats {
		out.Rows = append(out.Rows, bridge.MediaRow{
			ID: f.ID, Ext: f.Ext, Height: f.Height, Tbr: f.Tbr,
			Size: f.Size, Audio: f.Audio, Merge: f.Merge,
		})
	}
	return out, nil
}
