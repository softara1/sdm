package ui

import (
	"context"
	"fmt"

	"munazzil/mediapage"
)

// addMediaPage backs the bridge's /api/add-media endpoint: the browser
// badge sent a video page address (YouTube and similar). The bundled yt-dlp
// resolves it to one direct file, which is queued like any other download
// (autostart off, the user starts it from the queue). Any failure travels
// back to the badge as an error it can show.
func (u *UI) addMediaPage(ctx context.Context, pageURL, quality, referrer string) error {
	if u.mgr == nil {
		return fmt.Errorf("engine unavailable")
	}
	tool := mediapage.FindTool()
	if tool == "" {
		return fmt.Errorf("tool_missing")
	}
	res, err := mediapage.Resolve(ctx, tool, pageURL, quality)
	if err != nil {
		return err
	}
	if _, err := u.mgr.AddWithOptions(ctx, res.URL, "", res.Filename, false); err != nil {
		return err
	}
	if u.inv != nil {
		u.inv()
	}
	return nil
}
