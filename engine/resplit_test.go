package engine

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// throttledRangeServer serves content with Range support, deliberately
// slow for requests whose range starts in the file's second half, so the
// first-half connection finishes early and must re-split the slow tail.
func throttledRangeServer(t *testing.T, content []byte, slowAfter int64) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		size := int64(len(content))
		start, end := int64(0), size-1
		code := http.StatusOK
		if h := r.Header.Get("Range"); h != "" {
			code = http.StatusPartialContent
			fmt.Sscanf(h, "bytes=%d-%d", &start, &end)
			if end > size-1 {
				end = size - 1
			}
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, size))
		}
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Length", fmt.Sprint(end-start+1))
		w.WriteHeader(code)
		if r.Method == http.MethodHead {
			return
		}
		slow := start >= slowAfter
		pos := start
		for pos <= end {
			n := int64(16384)
			if pos+n-1 > end {
				n = end - pos + 1
			}
			if _, err := w.Write(content[pos : pos+n]); err != nil {
				return
			}
			pos += n
			if slow {
				time.Sleep(15 * time.Millisecond)
			}
		}
	}))
}

func TestResplitRefinesSlowTail(t *testing.T) {
	old := minSplitBytes
	minSplitBytes = 64 * 1024
	defer func() { minSplitBytes = old }()

	size := 2 << 20 // 2 MiB
	content := make([]byte, size)
	if _, err := rand.Read(content); err != nil {
		t.Fatal(err)
	}
	srv := throttledRangeServer(t, content, int64(size/2))
	defer srv.Close()

	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	m.Segments = 2
	d, err := m.Add(context.Background(), srv.URL+"/file.bin")
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Start(d.ID); err != nil {
		t.Fatal(err)
	}
	maxSegsSeen := 0
	deadline := time.Now().Add(60 * time.Second)
	for {
		info := findInfo(m.Snapshot(), d.ID)
		if len(info.Segs) > maxSegsSeen {
			maxSegsSeen = len(info.Segs)
		}
		if info.Status == StatusDone || info.Status == StatusError {
			if info.Status == StatusError {
				t.Fatalf("download errored: %s", info.Err)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out; status=%s done=%d/%d", info.Status, info.Done, info.Size)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if maxSegsSeen <= 2 {
		t.Fatalf("no re-split happened: max segments seen %d", maxSegsSeen)
	}
	got, err := os.ReadFile(filepath.Join(m.DownloadDir(), d.Filename))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(content) {
		t.Fatalf("size %d, want %d", len(got), len(content))
	}
	for i := range got {
		if got[i] != content[i] {
			t.Fatalf("byte %d differs", i)
		}
	}
}

// findInfo returns the snapshot row for id (zero value when absent).
func findInfo(list []Info, id string) Info {
	for _, in := range list {
		if in.ID == id {
			return in
		}
	}
	return Info{}
}

func TestSplitLargestLockedBounds(t *testing.T) {
	old := minSplitBytes
	minSplitBytes = 1 << 20
	defer func() { minSplitBytes = old }()
	d := &Download{Segments: splitSegments(8<<20, 2)}
	idx, ok := d.splitLargestLocked(2)
	if !ok {
		t.Fatal("expected a split")
	}
	if len(d.Segments) != 3 {
		t.Fatalf("segments %d, want 3", len(d.Segments))
	}
	b := d.Segments[idx]
	adjacent := false
	for i, a := range d.Segments {
		if i != idx && a.End+1 == b.Start {
			adjacent = true
		}
	}
	if !adjacent {
		t.Fatalf("new segment at %d not adjacent to any parent", b.Start)
	}
	var total int64
	for _, s := range d.Segments {
		if s.length() < minSplitBytes {
			t.Fatalf("segment below minSplit: %d", s.length())
		}
		total += s.length()
	}
	if total != 8<<20 {
		t.Fatalf("coverage %d, want %d", total, 8<<20)
	}
	// The map fills at maxSegs and stops.
	for ok {
		_, ok = d.splitLargestLocked(2)
	}
	if len(d.Segments) > maxSegs(2) {
		t.Fatalf("grew past ceiling: %d", len(d.Segments))
	}
	var sum int64
	for _, s := range d.Segments {
		sum += s.length()
	}
	if sum != 8<<20 {
		t.Fatalf("coverage after fills: %d, want %d", sum, 8<<20)
	}
}

// TestResplitResumeKeepsRefinedMap proves a re-split map survives a
// manager restart: more segments than segCount resume correctly.
func TestResplitResumeKeepsRefinedMap(t *testing.T) {
	old := minSplitBytes
	minSplitBytes = 64 * 1024
	defer func() { minSplitBytes = old }()

	size := 8 << 20
	content := make([]byte, size)
	rand.Read(content)
	srv := throttledRangeServer(t, content, int64(size)) // full speed
	defer srv.Close()

	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	// Hand-craft a refined map: 5 segments, first one done on disk.
	// No autostart: the engine must not touch the crafted map.
	d, err := m.AddWithOptions(context.Background(), srv.URL+"/f.bin", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	d.mu.Lock()
	d.Segments = splitSegments(d.Size, 5)
	part, err := os.OpenFile(d.partPath(), os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	part.Truncate(d.Size)
	// Complete segment 0 on disk.
	n, _ := part.WriteAt(content[:d.Segments[0].length()], 0)
	d.Segments[0].Done = int64(n)
	d.mu.Unlock()
	part.Close()
	d.saveState()
	m2, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	defer m2.Close()
	info := findInfo(m2.Snapshot(), d.ID)
	if len(info.Segs) != 5 {
		t.Fatalf("resumed map has %d segments, want 5", len(info.Segs))
	}
	if err := m2.Start(d.ID); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		in := findInfo(m2.Snapshot(), d.ID)
		if in.Status == StatusDone || in.Status == StatusError {
			if in.Status == StatusError {
				t.Fatalf("errored: %s", in.Err)
			}
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	got, err := os.ReadFile(filepath.Join(dir, "dl", d.Filename))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(content) {
		t.Fatalf("size %d", len(got))
	}
	for i := range got {
		if got[i] != content[i] {
			t.Fatalf("byte %d differs", i)
		}
	}
}
