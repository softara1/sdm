package engine

import (
	"context"
	"crypto/sha256"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func TestQueueLimitsConfigureValidationAndIsolation(t *testing.T) {
	m := newQueueTestManager(t)
	if err := m.ConfigureQueue("main", 3, 2); err != nil {
		t.Fatal(err)
	}
	q2, err := m.CreateQueue("two")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now().Add(time.Hour)
	stop := start.Add(time.Hour)
	if err = m.ScheduleQueue("main", &start, &stop, 3, 2); err != nil {
		t.Fatal(err)
	}
	if err = m.ConfigureQueue("main", 2, 0); err != nil {
		t.Fatal(err)
	}
	for _, v := range [][2]int{{0, 1}, {9, 1}, {1, -1}, {1, 100}} {
		if m.ConfigureQueue("main", v[0], v[1]) == nil {
			t.Fatalf("accepted %v", v)
		}
	}
	for _, q := range m.Queues() {
		if q.ID == "main" && (q.MaxConcurrent != 2 || q.MaxRetries != 0 || q.StartAt == nil || !q.StartAt.Equal(start) || q.StopAt == nil || !q.StopAt.Equal(stop)) {
			t.Fatalf("main: %+v", q)
		}
		if q.ID == q2.ID && (q.MaxConcurrent != 1 || q.MaxRetries != 0 || q.StartAt != nil) {
			t.Fatalf("other queue changed: %+v", q)
		}
	}
	if m.ConfigureQueue("missing", 1, 0) == nil {
		t.Fatal("unknown queue accepted")
	}
}

// Serve tiny local files behind a gate. Three simultaneous downloads need
// three independent GETs, not three segments of the same download.
func TestQueueLimitsConcurrencyIsReal(t *testing.T) {
	m := newQueueTestManager(t)
	m.Segments = 1
	var active, peak atomic.Int32
	started := make(chan struct{}, 8)
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1024")
		if r.Method == http.MethodHead {
			return
		}
		a := active.Add(1)
		defer active.Add(-1)
		for p := peak.Load(); a > p; p = peak.Load() {
			if peak.CompareAndSwap(p, a) {
				break
			}
		}
		started <- struct{}{}
		select {
		case <-release:
		case <-r.Context().Done():
			return
		}
		w.Write(make([]byte, 1024))
	}))
	defer srv.Close()
	for _, path := range []string{"/a", "/b", "/c", "/d"} {
		if _, err := m.AddToQueue(context.Background(), srv.URL+path); err != nil {
			t.Fatal(err)
		}
	}
	if err := m.ConfigureQueue("main", 3, 1); err != nil {
		t.Fatal(err)
	}
	if err := m.StartQueue("main"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		select {
		case <-started:
		case <-time.After(3 * time.Second):
			close(release)
			t.Fatal("did not launch three independent files")
		}
	}
	select {
	case <-started:
		close(release)
		t.Fatal("exceeded saved concurrency")
	case <-time.After(180 * time.Millisecond):
	}
	close(release)
	waitQueueIdle(t, m, 5*time.Second)
	if peak.Load() != 3 {
		t.Fatalf("peak GETs=%d", peak.Load())
	}
}

func TestQueueLimitsKnownSizeNonRangeHash(t *testing.T) {
	data := testData(32768)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		if r.Method != http.MethodHead {
			w.Write(data)
		}
	}))
	defer srv.Close()
	m := newQueueTestManager(t)
	d, err := m.AddToQueue(context.Background(), srv.URL+"/known.bin")
	if err != nil {
		t.Fatal(err)
	}
	if d.Size != int64(len(data)) || d.Resumable {
		t.Fatalf("probe: size=%d resumable=%v", d.Size, d.Resumable)
	}
	if err = m.StartQueue("main"); err != nil {
		t.Fatal(err)
	}
	waitForStatus(t, m, d.ID, StatusDone, 3*time.Second)
	got, err := os.ReadFile(filepath.Join(d.Dir, d.Filename))
	if err != nil {
		t.Fatal(err)
	}
	if sha256.Sum256(got) != sha256.Sum256(data) {
		t.Fatal("known-size non-range content mismatch")
	}
}

// Changing limits should not wait for a stalled file to finish. Reducing
// the limit does not kill current downloads or start more above the limit.
func TestQueueLimitsLiveIncreaseAndDecrease(t *testing.T) {
	m := newQueueTestManager(t)
	m.Segments = 1
	started := make(chan string, 8)
	gates := map[string]chan struct{}{}
	for _, path := range []string{"/a", "/b", "/c", "/d"} {
		gates[path] = make(chan struct{})
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1024")
		if r.Method == http.MethodHead {
			return
		}
		started <- r.URL.Path
		select {
		case <-gates[r.URL.Path]:
		case <-r.Context().Done():
			return
		}
		w.Write(make([]byte, 1024))
	}))
	defer srv.Close()
	// Close the manager first on any failure so handlers cannot hang server.Close.
	defer m.Close()
	for _, path := range []string{"/a", "/b", "/c", "/d"} {
		if _, err := m.AddToQueue(context.Background(), srv.URL+path); err != nil {
			t.Fatal(err)
		}
	}
	take := func() string {
		t.Helper()
		select {
		case path := <-started:
			return path
		case <-time.After(2 * time.Second):
			t.Fatal("download did not start promptly")
			return ""
		}
	}
	none := func() {
		t.Helper()
		select {
		case path := <-started:
			t.Fatalf("unexpected launch %s", path)
		case <-time.After(160 * time.Millisecond):
		}
	}
	if err := m.ConfigureQueue("main", 1, 1); err != nil {
		t.Fatal(err)
	}
	if err := m.StartQueue("main"); err != nil {
		t.Fatal(err)
	}
	a := take()
	none()
	if err := m.ConfigureQueue("main", 3, 1); err != nil {
		t.Fatal(err)
	}
	b, c := take(), take()
	none()
	if err := m.ConfigureQueue("main", 1, 1); err != nil {
		t.Fatal(err)
	}
	close(gates[a])
	none()
	close(gates[b])
	none()
	close(gates[c])
	last := take()
	close(gates[last])
	waitQueueIdle(t, m, 3*time.Second)
}
