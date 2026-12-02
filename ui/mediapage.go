package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"munazzil/mediapage"
)

// addMediaPage backs the bridge's /api/add-media endpoint: the browser
// badge sent a video page address (YouTube and similar). The bundled yt-dlp
// resolves it to one direct file, which is queued like any other download
// (autostart off, the user starts it from the queue). Failures go to
// media-error.log in the config folder so a user can send that file back,
// and travel to the badge as a short error key it can show.
func (u *UI) addMediaPage(ctx context.Context, pageURL, quality, referrer string) error {
	if u.mgr == nil {
		return fmt.Errorf("engine unavailable")
	}
	if u.popupHost != nil && os.Getenv("MNZ_NO_POPUP") != "1" {
		u.OpenMediaPopup(pageURL, quality)
		return nil
	}
	tool := mediapage.FindTool()
	if tool == "" {
		u.logMediaError(pageURL, quality, fmt.Errorf("tool_missing"))
		return fmt.Errorf("tool_missing")
	}
	res, err := mediapage.Resolve(ctx, tool, pageURL, quality)
	if err != nil {
		u.logMediaError(pageURL, quality, err)
		return err
	}
	// No second probe of the resolved address: it is fresh from yt-dlp and
	// signed, and a probe can be refused where the real download succeeds.
	if _, err := u.mgr.AddDirect(ctx, res.URL, "", res.Filename); err != nil {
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
