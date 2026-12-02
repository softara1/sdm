package engine

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func testData(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return b
}

func rangeServer(data []byte, name string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, name, time.Unix(1700000000, 0), bytes.NewReader(data))
	}))
}

// slowRangeServer serves data with full range support at a capped speed so
// tests can pause mid-download.
func slowRangeServer(data []byte, name string, bytesPerSec int64) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Accept-Ranges", "bytes")
		total := int64(len(data))
		if r.Method == http.MethodHead {
			w.Header().Set("Content-Length", fmt.Sprint(total))
			return
		}
		start, end := int64(0), total-1
		status := http.StatusOK
		if h := r.Header.Get("Range"); h != "" {
			if _, err := fmt.Sscanf(h, "bytes=%d-%d", &start, &end); err != nil {
				w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
				return
			}
			if end >= total {
				end = total - 1
			}
			status = http.StatusPartialContent
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, total))
		}
		w.Header().Set("Content-Length", fmt.Sprint(end-start+1))
		w.WriteHeader(status)
		chunk := int64(16 << 10)
		delay := time.Duration(chunk * int64(time.Second) / bytesPerSec)
		for off := start; off <= end; off += chunk {
			n := chunk
			if off+n > end+1 {
				n = end + 1 - off
			}
			if _, err := w.Write(data[off : off+n]); err != nil {
				return
			}
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			time.Sleep(delay)
		}
	}))
}

func waitStatus(t *testing.T, m *Manager, id string, want Status, timeout time.Duration) Info {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		for _, in := range m.Snapshot() {
			if in.ID == id && in.Status == want {
				return in
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	for _, in := range m.Snapshot() {
		if in.ID == id {
			t.Fatalf("timeout waiting for %s; last state %s err=%q done=%d/%d", want, in.Status, in.Err, in.Done, in.Size)
		}
	}
	t.Fatalf("download %s vanished", id)
	return Info{}
}

func TestSegmentedDownload(t *testing.T) {
	data := testData(4 << 20)
	srv := rangeServer(data, "file.bin")
	defer srv.Close()
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	m.Segments = 4
	d, err := m.Add(context.Background(), srv.URL+"/file.bin")
	if err != nil {
		t.Fatal(err)
	}
	in := waitStatus(t, m, d.ID, StatusDone, 60*time.Second)
	if in.Size != int64(len(data)) || in.Done != int64(len(data)) {
		t.Fatalf("size/done = %d/%d want %d", in.Size, in.Done, len(data))
	}
	got, err := os.ReadFile(filepath.Join(m.DownloadDir(), "file.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if sha256.Sum256(got) != sha256.Sum256(data) {
		t.Fatal("checksum mismatch")
	}
	if _, err := os.Stat(filepath.Join(m.DownloadDir(), "file.bin.mnz.part.json")); !os.IsNotExist(err) {
		t.Fatal("state file not cleaned up")
	}
}

func TestPauseResumeSameProcess(t *testing.T) {
	data := testData(8 << 20)
	srv := slowRangeServer(data, "big.bin", 4<<20)
	defer srv.Close()
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	m.Segments = 8
	d, err := m.Add(context.Background(), srv.URL+"/big.bin")
	if err != nil {
		t.Fatal(err)
	}
	// wait for some progress, then pause
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		for _, in := range m.Snapshot() {
			if in.ID == d.ID && in.Done > 1<<20 {
				goto paused
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("no progress")
paused:
	m.Pause(d.ID)
	in := waitStatus(t, m, d.ID, StatusPaused, 30*time.Second)
	if in.Done == 0 {
		t.Fatal("paused with zero progress")
	}
	if err := m.Start(d.ID); err != nil {
		t.Fatal(err)
	}
	waitStatus(t, m, d.ID, StatusDone, 60*time.Second)
	got, err := os.ReadFile(filepath.Join(m.DownloadDir(), "big.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if sha256.Sum256(got) != sha256.Sum256(data) {
		t.Fatal("checksum mismatch after resume")
	}
}

func TestResumeAcrossRestart(t *testing.T) {
	data := testData(8 << 20)
	srv := slowRangeServer(data, "restart.bin", 4<<20)
	defer srv.Close()
	dir := t.TempDir()
	cfg, dl := filepath.Join(dir, "cfg"), filepath.Join(dir, "dl")
	m, err := NewManager(cfg, dl)
	if err != nil {
		t.Fatal(err)
	}
	m.Segments = 8
	d, err := m.Add(context.Background(), srv.URL+"/restart.bin")
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		for _, in := range m.Snapshot() {
			if in.ID == d.ID && in.Done > 1<<20 {
				goto paused
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("no progress")
paused:
	m.Pause(d.ID)
	waitStatus(t, m, d.ID, StatusPaused, 30*time.Second)
	// simulate app restart: a fresh manager over the same directories
	m2, err := NewManager(cfg, dl)
	if err != nil {
		t.Fatal(err)
	}
	var found *Info
	for _, in := range m2.Snapshot() {
		if in.ID == d.ID {
			cp := in
			found = &cp
		}
	}
	if found == nil {
		t.Fatal("download lost across restart")
	}
	if found.Status != StatusPaused {
		t.Fatalf("restored status = %s, want paused", found.Status)
	}
	if found.Done == 0 {
		t.Fatal("restored progress is zero")
	}
	if err := m2.Start(d.ID); err != nil {
		t.Fatal(err)
	}
	waitStatus(t, m2, d.ID, StatusDone, 60*time.Second)
	got, err := os.ReadFile(filepath.Join(dl, "restart.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if sha256.Sum256(got) != sha256.Sum256(data) {
		t.Fatal("checksum mismatch after restart resume")
	}
}

func TestNonResumableSingleStream(t *testing.T) {
	data := testData(1 << 20)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.WriteHeader(http.StatusOK) // no Accept-Ranges, ignores Range
		_, _ = w.Write(data)
	}))
	defer srv.Close()
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := m.Add(context.Background(), srv.URL+"/stream.bin")
	if err != nil {
		t.Fatal(err)
	}
	waitStatus(t, m, d.ID, StatusDone, 60*time.Second)
	got, err := os.ReadFile(filepath.Join(m.DownloadDir(), "stream.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if sha256.Sum256(got) != sha256.Sum256(data) {
		t.Fatal("checksum mismatch single stream")
	}
}

func TestFilenameFromContentDisposition(t *testing.T) {
	data := testData(1024)
	name := "تقرير سنوي.pdf"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition",
			fmt.Sprintf("attachment; filename*=UTF-8''%s", urlQueryEscape(name)))
		http.ServeContent(w, r, "fallback.bin", time.Unix(1700000000, 0), bytes.NewReader(data))
	}))
	defer srv.Close()
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := m.Add(context.Background(), srv.URL+"/x")
	if err != nil {
		t.Fatal(err)
	}
	if d.Filename != name {
		t.Fatalf("filename = %q, want %q", d.Filename, name)
	}
	waitStatus(t, m, d.ID, StatusDone, 30*time.Second)
	if _, err := os.Stat(filepath.Join(m.DownloadDir(), name)); err != nil {
		t.Fatalf("arabic-named file missing: %v", err)
	}
}

func TestServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Add(context.Background(), srv.URL+"/missing"); err == nil {
		t.Fatal("expected error for 404")
	}
}

func TestUniqueName(t *testing.T) {
	data := testData(1024)
	srv := rangeServer(data, "dup.bin")
	defer srv.Close()
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(m.DownloadDir(), "dup.bin"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := m.Add(context.Background(), srv.URL+"/dup.bin")
	if err != nil {
		t.Fatal(err)
	}
	if d.Filename != "dup (1).bin" {
		t.Fatalf("filename = %q, want dup (1).bin", d.Filename)
	}
	waitStatus(t, m, d.ID, StatusDone, 30*time.Second)
	old, _ := os.ReadFile(filepath.Join(m.DownloadDir(), "dup.bin"))
	if string(old) != "old" {
		t.Fatal("existing file was overwritten")
	}
}

func urlQueryEscape(s string) string {
	var b bytes.Buffer
	for _, c := range []byte(s) {
		if c < 0x80 && c != ' ' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// --- Security hardening: negative tests ---

// swapServer serves replaceable content with ETags and honors If-Range
// like a real server: a stale validator gets a full 200 body.
type swapServer struct {
	mu   sync.Mutex
	data []byte
	etag string
	bps  int64
}

func (s *swapServer) set(data []byte, etag string) {
	s.mu.Lock()
	s.data, s.etag = data, etag
	s.mu.Unlock()
}

func (s *swapServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	data, etag, bps := s.data, s.etag, s.bps
	s.mu.Unlock()
	w.Header().Set("ETag", etag)
	if ir := r.Header.Get("If-Range"); ir != "" && ir != etag {
		w.Header().Set("Content-Length", fmt.Sprint(len(data)))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
		return
	}
	total := int64(len(data))
	w.Header().Set("Accept-Ranges", "bytes")
	if r.Method == http.MethodHead {
		w.Header().Set("Content-Length", fmt.Sprint(total))
		return
	}
	start, end := int64(0), total-1
	status := http.StatusOK
	if h := r.Header.Get("Range"); h != "" {
		if _, err := fmt.Sscanf(h, "bytes=%d-%d", &start, &end); err != nil {
			w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
			return
		}
		if end >= total {
			end = total - 1
		}
		status = http.StatusPartialContent
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, total))
	}
	w.Header().Set("Content-Length", fmt.Sprint(end-start+1))
	w.WriteHeader(status)
	chunk := int64(64 << 10)
	delay := time.Duration(chunk * int64(time.Second) / bps)
	for off := start; off <= end; off += chunk {
		n := chunk
		if off+n > end+1 {
			n = end + 1 - off
		}
		if _, err := w.Write(data[off : off+n]); err != nil {
			return
		}
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		time.Sleep(delay)
	}
}

func TestFilenameTraversalBlocked(t *testing.T) {
	cases := []string{
		`attachment; filename="../../evil.exe"`,
		`attachment; filename="..\\..\\evil.exe"`,
		`attachment; filename="C:\\Windows\\System32\\evil.dll"`,
		`attachment; filename="/etc/passwd"`,
		`attachment; filename*="utf-8''..%2F..%2Fevil.exe"`,
	}
	dir := t.TempDir()
	for _, cd := range cases {
		got := filenameFrom(cd, "https://example.com/f.bin")
		if strings.ContainsAny(got, `/\:`) {
			t.Fatalf("%q produced unsafe name %q", cd, got)
		}
		joined := filepath.Clean(filepath.Join(dir, got))
		if joined != dir && !strings.HasPrefix(joined, dir+string(os.PathSeparator)) {
			t.Fatalf("%q escapes dir: %q", cd, joined)
		}
	}
}

func TestResumeRestartsWhenServerReplacesFile(t *testing.T) {
	a := testData(6 << 20)
	b := testData(6 << 20)
	sw := &swapServer{bps: 2 << 20}
	sw.set(a, `"v1"`)
	srv := httptest.NewServer(sw)
	defer srv.Close()
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	m.Segments = 1 // one stream: ~3s at 2MB/s, a safe pause window
	d, err := m.Add(context.Background(), srv.URL+"/big.bin")
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		for _, in := range m.Snapshot() {
			if in.ID == d.ID && in.Done > 1<<20 {
				goto paused
			}
		}
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatal("no progress before pause")
paused:
	m.Pause(d.ID)
	waitStatus(t, m, d.ID, StatusPaused, 30*time.Second)
	// server replaces the resource while we are paused
	sw.set(b, `"v2"`)
	if err := m.Start(d.ID); err != nil {
		t.Fatal(err)
	}
	in := waitStatus(t, m, d.ID, StatusDone, 90*time.Second)
	if in.Done != int64(len(b)) {
		t.Fatalf("done=%d want %d", in.Done, len(b))
	}
	got, err := os.ReadFile(filepath.Join(m.DownloadDir(), "big.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if sha256.Sum256(got) != sha256.Sum256(b) {
		t.Fatal("final file is not the replacement content: bytes were stitched")
	}
}

func TestContentRangeMismatchRejected(t *testing.T) {
	data := testData(2 << 20)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		total := int64(len(data))
		if r.Method == http.MethodHead {
			w.Header().Set("Accept-Ranges", "bytes")
			w.Header().Set("Content-Length", fmt.Sprint(total))
			return
		}
		// broken server: claims the range starts at 0 no matter what
		var end int64 = total - 1
		fmt.Sscanf(r.Header.Get("Range"), "bytes=%*d-%d", &end)
		if end >= total {
			end = total - 1
		}
		w.Header().Set("Content-Range", fmt.Sprintf("bytes 0-%d/%d", end, total))
		w.Header().Set("Content-Length", fmt.Sprint(end+1))
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write(data[:end+1])
	}))
	defer srv.Close()
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close() // Wait for final state writes before TempDir cleanup on Windows.
	m.Segments = 4
	d, err := m.Add(context.Background(), srv.URL+"/x.bin")
	if err != nil {
		t.Fatal(err)
	}
	waitStatus(t, m, d.ID, StatusError, 60*time.Second)
	if _, err := os.Stat(filepath.Join(m.DownloadDir(), "x.bin")); !os.IsNotExist(err) {
		t.Fatal("corrupt final file must not exist")
	}
}

func TestSaveStateConcurrentNeverTorn(t *testing.T) {
	dir := t.TempDir()
	d := &Download{
		ID: "conc", URL: "https://example.com/f.bin", Filename: "f.bin",
		Dir: dir, Size: 1 << 20, Resumable: true, Status: StatusRunning,
		Segments: []Segment{{Start: 0, End: 1 << 20}},
	}
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				d.mu.Lock()
				d.Segments[0].Done = int64(g*50 + i)
				d.mu.Unlock()
				d.saveState()
			}
		}(g)
	}
	wg.Wait()
	if _, err := LoadState(d.statePath()); err != nil {
		t.Fatalf("torn state file: %v", err)
	}
}

func TestCloseFlushesState(t *testing.T) {
	data := testData(8 << 20)
	srv := slowRangeServer(data, "c.bin", 1<<20) // 2 streams x 1MB/s: ~4s
	defer srv.Close()
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	m.Segments = 2
	d, err := m.Add(context.Background(), srv.URL+"/c.bin")
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		for _, in := range m.Snapshot() {
			if in.ID == d.ID && in.Done > 0 {
				goto closing
			}
		}
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatal("no progress before close")
closing:
	m.Close() // must pause and flush without hanging
	st, err := LoadState(filepath.Join(m.DownloadDir(), "c.bin.mnz.part.json"))
	if err != nil {
		t.Fatalf("no readable state after close: %v", err)
	}
	if st.ID != d.ID || st.Status != StatusPaused {
		t.Fatalf("state = %v/%v", st.ID, st.Status)
	}
}

func TestTLSVerificationNotDisabled(t *testing.T) {
	m, err := NewManager(t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	tr, ok := m.client.Transport.(*http.Transport)
	if !ok {
		t.Fatal("unexpected transport type")
	}
	if tr.TLSClientConfig != nil && tr.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("TLS verification must never be disabled")
	}
}

func TestCorruptQueueDoesNotCrash(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "cfg")
	if err := os.MkdirAll(cfg, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg, "queue.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := NewManager(cfg, filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatalf("corrupt queue must not fail startup: %v", err)
	}
	if n := len(m.Snapshot()); n != 0 {
		t.Fatalf("expected empty queue, got %d", n)
	}
	if _, err := os.Stat(filepath.Join(cfg, "queue.json.corrupt")); err != nil {
		t.Fatal("corrupt queue was not backed up")
	}
}

// A HEAD that lies about its length (Content-Length: 0 for a real file,
// as files.catbox.moe does) must not produce a stalled zero-byte
// download: the probe falls back to a ranged GET and the true bytes
// arrive.
func TestHeadZeroLengthFallback(t *testing.T) {
	data := testData(2 << 20)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.Header().Set("Content-Length", "0") // broken, like files.catbox.moe
			return
		}
		http.ServeContent(w, r, "file.zip", time.Unix(1700000000, 0), bytes.NewReader(data))
	}))
	defer srv.Close()
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := m.Add(context.Background(), srv.URL+"/file.zip")
	if err != nil {
		t.Fatal(err)
	}
	if d.Size != int64(len(data)) || !d.Resumable {
		t.Fatalf("probe = size %d resumable %v, want %d true", d.Size, d.Resumable, len(data))
	}
	waitStatus(t, m, d.ID, StatusDone, 30*time.Second)
	got, err := os.ReadFile(filepath.Join(m.DownloadDir(), "file.zip"))
	if err != nil {
		t.Fatal(err)
	}
	if sha256.Sum256(got) != sha256.Sum256(data) {
		t.Fatal("checksum mismatch after HEAD zero-length fallback")
	}
}

// A server that never sends response headers must surface an error
// state, not hang forever showing "running" at 0 bytes.
func TestHeaderTimeoutSurfacesError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.Header().Set("Content-Length", "10")
			return
		}
		time.Sleep(3 * time.Second) // headers arrive too late
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	m.client.Transport.(*http.Transport).ResponseHeaderTimeout = 300 * time.Millisecond
	d, err := m.Add(context.Background(), srv.URL+"/slow.bin")
	if err != nil {
		t.Fatal(err)
	}
	info := waitStatus(t, m, d.ID, StatusError, 15*time.Second)
	if info.Err == "" {
		t.Fatal("expected error text after header timeout")
	}
}

// A completed row must reopen showing its full size, not 0 B: finish()
// clears the segments, so reload restores done from Size.
func TestCompletedRowRestoresFullSize(t *testing.T) {
	data := testData(1 << 20)
	srv := rangeServer(data, "file.bin")
	defer srv.Close()
	dir := t.TempDir()
	cfg, dl := filepath.Join(dir, "cfg"), filepath.Join(dir, "dl")
	m, err := NewManager(cfg, dl)
	if err != nil {
		t.Fatal(err)
	}
	d, err := m.Add(context.Background(), srv.URL+"/file.bin")
	if err != nil {
		t.Fatal(err)
	}
	waitStatus(t, m, d.ID, StatusDone, 30*time.Second)
	m.Close()
	m2, err := NewManager(cfg, dl)
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range m2.Snapshot() {
		if in.ID == d.ID {
			if in.Status != StatusDone || in.Done != in.Size || in.Done != int64(len(data)) {
				t.Fatalf("reopened row = %s %d/%d, want done %d/%d", in.Status, in.Done, in.Size, len(data), len(data))
			}
			return
		}
	}
	t.Fatal("completed row vanished after reopen")
}

func TestCategorize(t *testing.T) {
	cases := map[string]Category{
		"file.zip": CatArchives, "ISO.7Z": CatArchives,
		"report.pdf": CatDocuments, "notes.txt": CatDocuments,
		"song.mp3": CatMusic, "track.FLAC": CatMusic,
		"setup.exe": CatPrograms, "app.apk": CatPrograms,
		"movie.mp4": CatVideo, "clip.MKV": CatVideo,
		"photo.png": CatOther, "noext": CatOther,
	}
	for name, want := range cases {
		if got := Categorize(name); got != want {
			t.Errorf("Categorize(%q) = %v want %v", name, got, want)
		}
	}
}

func TestRateLimiterThrottles(t *testing.T) {
	l := &RateLimiter{}
	// Unlimited: no waiting.
	start := time.Now()
	if err := l.Wait(context.Background(), 1<<20); err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > 50*time.Millisecond {
		t.Fatal("unlimited limiter blocked")
	}
	// 128 KB/s: two 64 KB chunks beyond the initial burst must take ~1s.
	l.SetRate(128 << 10)
	// The first one-second burst passes immediately by design.
	for i := 0; i < 3; i++ {
		if err := l.Wait(context.Background(), 64<<10); err != nil {
			t.Fatal(err)
		}
	}
	// Steady state: 128 KB more at 128 KB/s takes about a second.
	start = time.Now()
	for i := 0; i < 2; i++ {
		if err := l.Wait(context.Background(), 64<<10); err != nil {
			t.Fatal(err)
		}
	}
	el := time.Since(start)
	if el < 900*time.Millisecond {
		t.Fatalf("limiter too fast: %v", el)
	}
	if el > 3*time.Second {
		t.Fatalf("limiter too slow: %v", el)
	}
	if l.Rate() != 128<<10 {
		t.Fatal("Rate mismatch")
	}
	l.SetRate(0)
	if l.Rate() != 0 {
		t.Fatal("rate not cleared")
	}
}

func TestRateLimiterRespectsCancel(t *testing.T) {
	l := &RateLimiter{}
	l.SetRate(1024)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if err := l.Wait(ctx, 1<<20); err == nil {
		t.Fatal("expected ctx error while throttled")
	}
}

func TestRemoveCompleted(t *testing.T) {
	data := testData(1 << 20)
	srv := rangeServer(data, "done.bin")
	defer srv.Close()
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := m.Add(context.Background(), srv.URL+"/done.bin")
	if err != nil {
		t.Fatal(err)
	}
	waitStatus(t, m, d.ID, StatusDone, 60*time.Second)
	m.RemoveCompleted()
	if n := len(m.Snapshot()); n != 0 {
		t.Fatalf("snapshot len = %d want 0", n)
	}
	// The completed file stays on disk; only the list row is gone.
	if _, err := os.Stat(filepath.Join(m.DownloadDir(), "done.bin")); err != nil {
		t.Fatal("completed file was removed with its row")
	}
}

func TestReDownloadKeepsOriginalFile(t *testing.T) {
	data := testData(1 << 20)
	srv := rangeServer(data, "file.bin")
	defer srv.Close()
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	m.Segments = 2
	d, err := m.Add(context.Background(), srv.URL+"/file.bin")
	if err != nil {
		t.Fatal(err)
	}
	waitStatus(t, m, d.ID, StatusDone, 60*time.Second)
	orig := filepath.Join(m.DownloadDir(), "file.bin")
	before, err := os.ReadFile(orig)
	if err != nil {
		t.Fatal(err)
	}
	d2, err := m.ReDownload(context.Background(), d.ID)
	if err != nil {
		t.Fatal(err)
	}
	waitStatus(t, m, d2.ID, StatusDone, 60*time.Second)
	after, err := os.ReadFile(orig)
	if err != nil {
		t.Fatal(err)
	}
	if sha256.Sum256(before) != sha256.Sum256(after) {
		t.Fatal("original file changed by re-download")
	}
	// The new copy lands under a distinct name, nothing overwritten.
	entries, err := os.ReadDir(m.DownloadDir())
	if err != nil {
		t.Fatal(err)
	}
	files := 0
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) != ".part" && filepath.Ext(e.Name()) != ".json" {
			files++
		}
	}
	if files != 2 {
		t.Fatalf("files in dir = %d want 2", files)
	}
}

func TestProbeURLReportsRealFacts(t *testing.T) {
	payload := bytes.Repeat([]byte("x"), 12345)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="تقرير سنوي.pdf"`)
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Length", "12345")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(payload)
	}))
	defer srv.Close()
	m, err := NewManager(filepath.Join(t.TempDir(), "cfg"), filepath.Join(t.TempDir(), "dl"))
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	pr, err := m.ProbeURL(context.Background(), srv.URL+"/file.bin")
	if err != nil {
		t.Fatal(err)
	}
	if pr.Size != 12345 {
		t.Fatalf("size = %d, want 12345", pr.Size)
	}
	if pr.Filename != "تقرير سنوي.pdf" {
		t.Fatalf("filename = %q", pr.Filename)
	}
	if !pr.Resumable {
		t.Fatal("expected resumable")
	}
}

func TestProbeURLUnknownSizeStaysUnknown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// No Content-Length anywhere and no range support: the source
		// does not reveal a size, and the probe must say so (-1)
		// rather than invent a number. Chunked writes keep the length
		// unknown even on the fallback GET.
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			w.(http.Flusher).Flush()
			_, _ = w.Write([]byte("data"))
		}
	}))
	defer srv.Close()
	m, err := NewManager(filepath.Join(t.TempDir(), "cfg"), filepath.Join(t.TempDir(), "dl"))
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	pr, err := m.ProbeURL(context.Background(), srv.URL+"/stream")
	if err != nil {
		t.Fatal(err)
	}
	if pr.Size != -1 {
		t.Fatalf("size = %d, want -1 (unknown)", pr.Size)
	}
}

func TestAddWithOptionsHonorsDirAndName(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "10")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	m, err := NewManager(filepath.Join(t.TempDir(), "cfg"), filepath.Join(t.TempDir(), "dl"))
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	dest := t.TempDir()
	d, err := m.AddWithOptions(context.Background(), srv.URL+"/a.bin", dest, "اسم مخصص.zip", false)
	if err != nil {
		t.Fatal(err)
	}
	if d.Dir != dest {
		t.Fatalf("dir = %q, want %q", d.Dir, dest)
	}
	if d.Filename != "اسم مخصص.zip" {
		t.Fatalf("filename = %q", d.Filename)
	}
	if d.Status != StatusQueued {
		t.Fatalf("status = %v, want queued (autostart=false)", d.Status)
	}
}

func TestAddWithOptionsSanitizesTypedName(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "10")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	base := t.TempDir()
	m, err := NewManager(filepath.Join(base, "cfg"), filepath.Join(base, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	dest := filepath.Join(base, "dest")
	d, err := m.AddWithOptions(context.Background(), srv.URL+"/a.bin", dest, `..\..\evil.exe`, false)
	if err != nil {
		t.Fatal(err)
	}
	joined := filepath.Clean(filepath.Join(d.Dir, d.Filename))
	if !strings.HasPrefix(joined, filepath.Clean(dest)+string(os.PathSeparator)) {
		t.Fatalf("typed name escapes dest dir: %q", joined)
	}
}

func TestAddWithOptionsDoesNotOverwrite(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "10")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	m, err := NewManager(filepath.Join(t.TempDir(), "cfg"), filepath.Join(t.TempDir(), "dl"))
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	dest := t.TempDir()
	// A file with the same name already exists (the user's own file):
	// the new download must take a "(1)" name, never overwrite.
	existing := filepath.Join(dest, "report.pdf")
	if err := os.WriteFile(existing, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := m.AddWithOptions(context.Background(), srv.URL+"/report.pdf", dest, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if d.Filename == "report.pdf" {
		t.Fatal("would overwrite the user's existing file")
	}
	got, err := os.ReadFile(existing)
	if err != nil || string(got) != "mine" {
		t.Fatalf("existing file touched: %q %v", got, err)
	}
}

func TestAddDirectQueuesWithoutProbe(t *testing.T) {
	cfg := t.TempDir()
	dl := t.TempDir()
	m, err := NewManager(cfg, dl)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	// An unroutable address proves no probe happens: a probed add would fail.
	d, err := m.AddDirect(context.Background(), "https://10.255.255.1/v.mp4", "", "My Video Title.mp4")
	if err != nil {
		t.Fatal(err)
	}
	if d.Size != -1 || d.Status != StatusQueued {
		t.Fatalf("size=%d status=%v", d.Size, d.Status)
	}
	if d.Filename != "My Video Title.mp4" {
		t.Fatalf("filename %q", d.Filename)
	}
	if got := m.ConfigDir(); got != cfg {
		t.Fatalf("ConfigDir %q", got)
	}
	if _, err := m.AddDirect(context.Background(), "ftp://x/v.mp4", "", ""); err == nil {
		t.Fatal("accepted a non-http url")
	}
}
