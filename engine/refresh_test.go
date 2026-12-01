package engine

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// A link dies halfway (410). The same file under a new address is swapped in
// and the download finishes from the bytes already on disk, not from zero.
func TestRefreshURLResumesFromPartialFile(t *testing.T) {
	data := testData(3 << 20)
	var oldDead atomic.Bool
	var mu sync.Mutex
	var newRanges []string
	serve := func(w http.ResponseWriter, r *http.Request, data []byte) {
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("ETag", `"v1"`)
		start, end := 0, len(data)-1
		if rg := r.Header.Get("Range"); strings.HasPrefix(rg, "bytes=") {
			parts := strings.SplitN(strings.TrimPrefix(rg, "bytes="), "-", 2)
			start, _ = strconv.Atoi(parts[0])
			if parts[1] != "" {
				end, _ = strconv.Atoi(parts[1])
			}
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, len(data)))
			w.Header().Set("Content-Length", strconv.Itoa(end-start+1))
			w.WriteHeader(206)
		} else {
			w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		}
		if r.Method == http.MethodHead {
			return
		}
		_, _ = w.Write(data[start : end+1])
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/old/file.bin":
			if oldDead.Load() {
				http.Error(w, "expired", 410)
				return
			}
			serve(w, r, data)
		case "/new/file.bin":
			mu.Lock()
			newRanges = append(newRanges, r.Method+" "+r.Header.Get("Range"))
			mu.Unlock()
			serve(w, r, data)
		case "/other/file.bin":
			serve(w, r, data[:len(data)-100]) // a different file: other size
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	m.Limiter.SetRate(400 << 10)
	d, err := m.Add(context.Background(), srv.URL+"/old/file.bin")
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		var got int64
		for _, in := range m.Snapshot() {
			got = in.Done
		}
		if got >= int64(len(data))*3/10 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	m.Pause(d.ID)
	waitStatus(t, m, d.ID, StatusPaused, 10*time.Second)
	before := m.Snapshot()[0].Done
	if before <= 0 || before >= int64(len(data)) {
		t.Fatalf("expected partial progress, got %d", before)
	}
	oldDead.Store(true)
	m.Limiter.SetRate(0)

	// a different file is refused and nothing changes
	if err := m.RefreshURL(context.Background(), d.ID, srv.URL+"/other/file.bin"); err == nil {
		t.Fatal("different size must be refused")
	}
	if in := m.Snapshot()[0]; in.URL != srv.URL+"/old/file.bin" || !strings.Contains(in.Err, "not the same file") {
		t.Fatalf("refused refresh must keep the old address and say why: url=%s err=%q", in.URL, in.Err)
	}
	// the right file is accepted
	if err := m.RefreshURL(context.Background(), d.ID, srv.URL+"/new/file.bin"); err != nil {
		t.Fatal(err)
	}
	if in := m.Snapshot()[0]; in.URL != srv.URL+"/new/file.bin" || in.Err != "" {
		t.Fatalf("refresh not applied: url=%s err=%q", in.URL, in.Err)
	}
	if err := m.Start(d.ID); err != nil {
		t.Fatal(err)
	}
	in := waitStatus(t, m, d.ID, StatusDone, 30*time.Second)
	got, err := os.ReadFile(filepath.Join(in.Dir, in.Filename))
	if err != nil {
		t.Fatal(err)
	}
	if sha256.Sum256(got) != sha256.Sum256(data) {
		t.Fatal("final file differs from the source")
	}
	mu.Lock()
	defer mu.Unlock()
	resumed := false
	for _, r := range newRanges {
		if strings.HasPrefix(r, "GET bytes=") && !strings.HasPrefix(r, "GET bytes=0-") {
			resumed = true
		}
	}
	if !resumed {
		t.Fatalf("new address never got a ranged request past byte 0 (restart from zero?): %v", newRanges)
	}
}

func TestRefreshURLRefusesFinishedOrBadURL(t *testing.T) {
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if err := m.RefreshURL(context.Background(), "nope", "ftp://x/y"); err == nil {
		t.Fatal("non-http link must be refused")
	}
	if err := m.RefreshURL(context.Background(), "nope", "https://example.com/a"); err == nil {
		t.Fatal("unknown id must be refused")
	}
}
