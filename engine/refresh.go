package engine

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// RefreshURL swaps the address of an unfinished download for a new one
// (IDM's "refresh download address") so a dead or expired link can continue
// from the bytes already on disk. The new address must point at the same
// file: when both sides report a size, the sizes must match, and when both
// report an ETag or Last-Modified, those must match too. Otherwise the old
// address and the partial file stay untouched and the row shows why.
func (m *Manager) RefreshURL(ctx context.Context, id, newURL string) error {
	newURL = strings.TrimSpace(newURL)
	u, err := url.Parse(newURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return errors.New("invalid URL: must start with http:// or https://")
	}
	m.mu.Lock()
	d := m.byID[id]
	m.mu.Unlock()
	if d == nil {
		return errors.New("download not found")
	}
	d.mu.Lock()
	st, size, etag, lastmod := d.Status, d.Size, d.ETag, d.LastMod
	d.mu.Unlock()
	if st == StatusRunning || st == StatusDone {
		return errors.New("refresh needs a paused, failed or queued download")
	}
	nsize, _, netag, nlast, nres, err := m.probe(ctx, newURL)
	if err != nil {
		d.mu.Lock()
		d.Err = "refresh failed: " + err.Error()
		d.mu.Unlock()
		return err
	}
	var why string
	switch {
	case size > 0 && nsize > 0 && size != nsize:
		why = fmt.Sprintf("size differs (%d vs %d bytes)", size, nsize)
	case etag != "" && netag != "" && etag != netag:
		why = "ETag differs"
	case lastmod != "" && nlast != "" && lastmod != nlast:
		why = "Last-Modified differs"
	}
	if why != "" {
		d.mu.Lock()
		d.Err = "new link is not the same file: " + why
		d.mu.Unlock()
		return errors.New(why)
	}
	d.mu.Lock()
	d.URL = newURL
	d.Err = ""
	d.runErr = nil
	if etag == "" && netag != "" {
		d.ETag = netag
	}
	if lastmod == "" && nlast != "" {
		d.LastMod = nlast
	}
	if nres {
		d.Resumable = true
	}
	if d.Status == StatusError {
		d.Status = StatusPaused
	}
	d.mu.Unlock()
	m.mu.Lock()
	m.saveQueueLocked()
	m.mu.Unlock()
	return nil
}
