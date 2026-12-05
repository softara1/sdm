package engine

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"munazzil/toolfetch"
)

// Real merge proof. It downloads the verified FFmpeg, so it only runs when
// MNZ_REAL_FFMPEG=1 (the runner workflow sets it).
func TestPairDownloadRealMerge(t *testing.T) {
	if os.Getenv("MNZ_REAL_FFMPEG") != "1" {
		t.Skip("set MNZ_REAL_FFMPEG=1")
	}
	cfg, dl, src := t.TempDir(), t.TempDir(), t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	ff, err := toolfetch.Ensure(ctx, cfg, toolfetch.FFmpeg(), nil)
	if err != nil {
		t.Fatal(err)
	}
	full := filepath.Join(src, "full.mp4")
	if out, err := exec.Command(ff, "-y", "-f", "lavfi", "-i", "testsrc=size=320x240:rate=15:duration=3",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=3", "-c:v", "mpeg4", "-c:a", "aac", "-shortest", full).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	vid, aud := filepath.Join(src, "v.mp4"), filepath.Join(src, "a.m4a")
	if out, err := exec.Command(ff, "-y", "-i", full, "-an", "-c", "copy", vid).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	if out, err := exec.Command(ff, "-y", "-i", full, "-vn", "-c", "copy", aud).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/v.mp4", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, vid) })
	mux.HandleFunc("/a.m4a", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, aud) })
	srv := httptest.NewServer(mux)
	defer srv.Close()

	m, err := NewManager(cfg, dl)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	d, err := m.AddDirectPair(ctx, srv.URL+"/v.mp4", srv.URL+"/a.m4a", "", "Pair Test.mp4")
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Start(d.ID); err != nil {
		t.Fatal(err)
	}
	final := filepath.Join(d.Dir, "Pair Test.mp4")
	deadline := time.Now().Add(6 * time.Minute)
	for time.Now().Before(deadline) {
		for _, in := range m.Snapshot() {
			if in.ID == d.ID && in.Status == StatusDone {
				goto done
			}
			if in.ID == d.ID && in.Status == StatusError {
				t.Fatalf("pair errored: %+v", in)
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
	t.Fatal("pair download did not finish")
done:
	out, _ := exec.Command(ff, "-hide_banner", "-i", final).CombinedOutput()
	s := string(out)
	if !strings.Contains(s, "Video:") || !strings.Contains(s, "Audio:") {
		t.Fatalf("merged file lacks a stream:\n%s", s)
	}
	for _, left := range []string{d.videoPath(), d.audioPath()} {
		if _, err := os.Stat(left); err == nil {
			t.Fatalf("leftover %s", left)
		}
	}
	t.Logf("merged OK: video+audio present, %s", final)
}
