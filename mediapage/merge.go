package mediapage

// Merging separate video and audio files into one playable file with the
// verified FFmpeg binary. Streams are copied, never re-encoded, so a merge
// costs seconds and loses no quality.

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// MergePair combines videoPath (picture) and audioPath (sound) into
// outPath with ffmpeg's stream copy. The ffmpeg binary must already be
// verified (toolfetch); this function never downloads anything.
func MergePair(ctx context.Context, ffmpeg, videoPath, audioPath, outPath string) error {
	if ffmpeg == "" {
		return errors.New("tool_missing")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	args := []string{
		"-hide_banner", "-loglevel", "error", "-y",
		"-i", videoPath, "-i", audioPath,
		"-c", "copy", "-movflags", "+faststart",
		outPath,
	}
	cmd := exec.CommandContext(ctx, ffmpeg, args...)
	hideConsole(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		tail := strings.TrimSpace(string(out))
		if i := strings.LastIndex(tail, "\n"); i >= 0 {
			tail = tail[i+1:]
		}
		if len(tail) > 300 {
			tail = tail[:300]
		}
		if tail == "" {
			tail = err.Error()
		}
		return fmt.Errorf("merge_failed: %s", tail)
	}
	return nil
}
