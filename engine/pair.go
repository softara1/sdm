package engine

// Pair downloads: some video sites serve picture and sound as two files.
// The engine downloads the video with its normal segmented path, then the
// (usually small) sound track, then merges both with the verified FFmpeg
// binary. PairPhase is persisted after every step so a crash or an app
// exit resumes exactly where it stopped instead of starting over.

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"

	"munazzil/mediapage"
	"munazzil/toolfetch"
)

// finishPair runs after the video half completed: rename it aside, fetch
// the sound track, merge, and install the final file.
func (d *Download) finishPair(ctx context.Context, client *http.Client) {
	d.mu.Lock()
	phase := d.PairPhase
	d.mu.Unlock()

	if phase == "" {
		if err := os.Rename(d.partPath(), d.videoPath()); err != nil {
			d.setError(err)
			return
		}
		d.setPairPhase(pairVideo)
		phase = pairVideo
	}
	if phase == pairVideo {
		if err := d.fetchAudio(ctx, client); err != nil {
			if ctx.Err() != nil {
				d.setStatus(StatusPaused)
			} else {
				d.setError(err)
			}
			d.saveState()
			return
		}
		d.setPairPhase(pairAudio)
	}
	// Merge. FFmpeg is fetched and verified on first use (toolfetch).
	if d.cfgDir == "" {
		d.setError(fmt.Errorf("tool_missing"))
		d.saveState()
		return
	}
	ff, err := toolfetch.Ensure(ctx, d.cfgDir, toolfetch.FFmpeg(), nil)
	if err != nil {
		if ctx.Err() != nil {
			d.setStatus(StatusPaused)
		} else {
			d.setError(err)
		}
		d.saveState()
		return
	}
	final := filepath.Join(d.Dir, d.Filename)
	tmp := filepath.Join(d.Dir, ".mnz-merge-"+d.Filename)
	if err := mediapage.MergePair(ctx, ff, d.videoPath(), d.audioPath(), tmp); err != nil {
		if ctx.Err() != nil {
			d.setStatus(StatusPaused)
		} else {
			d.setError(err)
		}
		_ = os.Remove(tmp)
		d.saveState()
		return
	}
	if err := os.Rename(tmp, final); err != nil {
		d.setError(err)
		return
	}
	_ = os.Remove(d.videoPath())
	_ = os.Remove(d.audioPath())
	_ = os.Remove(d.statePath())
	d.mu.Lock()
	d.Segments = nil
	d.PairPhase = ""
	d.mu.Unlock()
	d.setStatus(StatusDone)
	if d.Size > 0 {
		atomic.StoreInt64(&d.done, d.Size+d.AudioSize)
	}
}

func (d *Download) setPairPhase(p string) {
	d.mu.Lock()
	d.PairPhase = p
	d.mu.Unlock()
	d.saveState()
}

// fetchAudio downloads the sound track in one stream. It is small next to
// the video; on failure the whole track is retried from zero (at most
// three passes), never stitched from two attempts.
func (d *Download) fetchAudio(ctx context.Context, client *http.Client) error {
	var last error
	for attempt := 0; attempt < 3; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		last = d.fetchAudioOnce(ctx, client)
		if last == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	return last
}

func (d *Download) fetchAudioOnce(ctx context.Context, client *http.Client) error {
	d.mu.Lock()
	url := d.AudioURL
	d.mu.Unlock()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	// Byte-exact body: no transparent gzip changing the merged result.
	req.Header.Set("Accept-Encoding", "identity")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("audio track: server returned status %d", resp.StatusCode)
	}
	f, err := os.OpenFile(d.audioPath(), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	// The audio length joins the row's total so progress stays honest.
	if resp.ContentLength > 0 {
		d.mu.Lock()
		d.AudioSize = resp.ContentLength
		d.mu.Unlock()
		d.saveState()
	}
	buf := make([]byte, 64*1024)
	for {
		if err := ctx.Err(); err != nil {
			f.Close()
			return err
		}
		if err := d.limiter.Wait(ctx, int64(len(buf))); err != nil {
			f.Close()
			return err
		}
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				return werr
			}
			atomic.AddInt64(&d.done, int64(n))
			d.maybeSaveState()
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			return rerr
		}
	}
	return f.Close()
}
