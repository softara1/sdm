package engine

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func newQueueTestManager(t *testing.T) *Manager {
	t.Helper()
	dir := t.TempDir()
	m, err := NewManager(dir, dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Close)
	return m
}

func waitForStatus(t *testing.T, m *Manager, id string, want Status, d time.Duration) {
	t.Helper()
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		for _, in := range m.Snapshot() {
			if in.ID == id && in.Status == want {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("download %s never reached %s", id, want)
}

func waitQueueIdle(t *testing.T, m *Manager, d time.Duration) QueueInfo {
	t.Helper()
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		qs := m.Queues()
		if len(qs) == 1 && !qs[0].Running && qs[0].Count == 0 {
			return qs[0]
		}
		time.Sleep(25 * time.Millisecond)
	}
	qs := m.Queues()
	t.Fatalf("queue never drained: %+v", qs)
	return QueueInfo{}
}

func TestQueueProcessesInOrder(t *testing.T) {
	m := newQueueTestManager(t)
	srv := rangeServer(testData(64<<10), "a.bin")
	defer srv.Close()
	ctx := context.Background()
	d1, err := m.AddToQueue(ctx, srv.URL+"/a.bin")
	if err != nil {
		t.Fatal(err)
	}
	d2, err := m.AddToQueue(ctx, srv.URL+"/b.bin")
	if err != nil {
		t.Fatal(err)
	}
	// Queued items must not start on their own.
	time.Sleep(150 * time.Millisecond)
	for _, in := range m.Snapshot() {
		if in.Status != StatusQueued {
			t.Fatalf("queued download started by itself: %s", in.Status)
		}
	}
	if err := m.StartQueue("main"); err != nil {
		t.Fatal(err)
	}
	waitForStatus(t, m, d1.ID, StatusDone, 10*time.Second)
	waitForStatus(t, m, d2.ID, StatusDone, 10*time.Second)
	q := waitQueueIdle(t, m, 10*time.Second)
	if q.Running || q.Count != 0 {
		t.Fatalf("queue not empty after completion: %+v", q)
	}
	_ = d2
}

func TestQueueFailedGoesToEndThenGivesUp(t *testing.T) {
	m := newQueueTestManager(t)
	good := rangeServer(testData(32<<10), "good.bin")
	defer good.Close()
	// Probes fine on HEAD but every GET fails, so the download errors
	// after registration.
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.Header().Set("Content-Length", "1024")
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer bad.Close()
	ctx := context.Background()
	b1, err := m.AddToQueue(ctx, bad.URL+"/x.bin")
	if err != nil {
		t.Fatalf("bad server rejected at probe: %v", err)
	}
	g1, err := m.AddToQueue(ctx, good.URL+"/good.bin")
	if err != nil {
		t.Fatal(err)
	}
	if err := m.ScheduleQueue("main", nil, nil, 1, 2); err != nil {
		t.Fatal(err)
	}
	if err := m.StartQueue("main"); err != nil {
		t.Fatal(err)
	}
	waitForStatus(t, m, g1.ID, StatusDone, 10*time.Second)
	// Two retries each carry a real 30-second per-item cooldown.
	waitQueueIdle(t, m, 75*time.Second)
	waitForStatus(t, m, b1.ID, StatusError, time.Second)
}

func TestQueueScheduledStart(t *testing.T) {
	m := newQueueTestManager(t)
	srv := rangeServer(testData(32<<10), "s.bin")
	defer srv.Close()
	ctx := context.Background()
	d1, err := m.AddToQueue(ctx, srv.URL+"/s.bin")
	if err != nil {
		t.Fatal(err)
	}
	when := time.Now().Add(400 * time.Millisecond)
	if err := m.ScheduleQueue("main", &when, nil, 1, 0); err != nil {
		t.Fatal(err)
	}
	if err := m.StartQueue("main"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	for _, in := range m.Snapshot() {
		if in.Status == StatusRunning || in.Status == StatusDone {
			t.Fatalf("scheduled queue started early: %s", in.Status)
		}
	}
	waitForStatus(t, m, d1.ID, StatusDone, 10*time.Second)
	waitQueueIdle(t, m, 10*time.Second)
}

func TestQueuePersistsAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	m, err := NewManager(dir, dir)
	if err != nil {
		t.Fatal(err)
	}
	srv := rangeServer(testData(16<<10), "p.bin")
	defer srv.Close()
	ctx := context.Background()
	d1, err := m.AddToQueue(ctx, srv.URL+"/p.bin")
	if err != nil {
		t.Fatal(err)
	}
	m.Close()

	m2, err := NewManager(dir, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer m2.Close()
	qs := m2.Queues()
	if len(qs) != 1 || qs[0].Count != 1 {
		t.Fatalf("queue not restored: %+v", qs)
	}
	if qs[0].Running {
		t.Fatal("restored queue must not be running")
	}
	if err := m2.StartQueue("main"); err != nil {
		t.Fatal(err)
	}
	waitForStatus(t, m2, d1.ID, StatusDone, 10*time.Second)
}

func TestCreateQueueAndRoute(t *testing.T) {
	data := testData(1 << 20)
	srv := rangeServer(data, "song.mp3")
	defer srv.Close()
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	qi, err := m.CreateQueue("طابور الموسيقى")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.CreateQueue("  "); err == nil {
		t.Fatal("empty name should fail")
	}
	d, err := m.AddToQueueID(context.Background(), srv.URL+"/song.mp3", qi.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.AddToQueueID(context.Background(), srv.URL+"/song.mp3", "nope"); err == nil {
		t.Fatal("unknown queue id should fail")
	}
	// Wrong-id adds leave an ordinary registered (queued) row.
	if got := dstatus(d); got != StatusQueued {
		t.Fatalf("status = %v", got)
	}
	found := false
	for _, q := range m.Queues() {
		if q.ID == qi.ID {
			found = true
			if q.Count != 1 || q.Name != "طابور الموسيقى" {
				t.Fatalf("queue = %+v", q)
			}
		}
	}
	if !found {
		t.Fatal("created queue missing from Queues()")
	}
	// Runs independently of main.
	if err := m.StartQueue(qi.ID); err != nil {
		t.Fatal(err)
	}
	in := waitStatus(t, m, d.ID, StatusDone, 60*time.Second)
	if in.Status != StatusDone {
		t.Fatal("not done")
	}
	// Persistence across restart.
	m2, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	found = false
	for _, q := range m2.Queues() {
		if q.ID == qi.ID {
			found = true
			if q.Running {
				t.Fatal("queue must come back stopped")
			}
		}
	}
	if !found {
		t.Fatal("queue did not persist")
	}
}

func TestQueueStopAtPausesInflight(t *testing.T) {
	data := testData(8 << 20)
	srv := slowRangeServer(data, "big.iso", 1<<20) // 1 MiB/s -> ~8s
	defer srv.Close()
	m := newQueueTestManager(t)
	m.Segments = 1
	d, err := m.AddToQueue(context.Background(), srv.URL+"/big.iso")
	if err != nil {
		t.Fatal(err)
	}
	stop := time.Now().Add(2 * time.Second)
	if err := m.ScheduleQueue("main", nil, &stop, 1, 0); err != nil {
		t.Fatal(err)
	}
	if err := m.StartQueue("main"); err != nil {
		t.Fatal(err)
	}
	// After the stop time passes, the in-flight item must be paused, not
	// left running, and the queue must report stopped.
	time.Sleep(4 * time.Second)
	if got := dstatus(d); got != StatusPaused {
		t.Fatalf("status after StopAt = %v want paused", got)
	}
	for _, q := range m.Queues() {
		if q.ID == "main" && q.Running {
			t.Fatal("queue should be stopped after StopAt")
		}
	}
	d.mu.Lock()
	done := d.done
	d.mu.Unlock()
	if done <= 0 {
		t.Fatal("progress should be preserved on disk")
	}
}

// The real 30s cooldown must not delay a healthy item behind a failed one.
// Stopping or closing during that wait must not sleep for its remaining time.
func TestQueueRetryCooldownDoesNotBlockHealthyOrStop(t *testing.T) {
	m := newQueueTestManager(t)
	var gets atomic.Int32
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.Header().Set("Content-Length", "1024")
			return
		}
		gets.Add(1)
		w.WriteHeader(500)
	}))
	defer bad.Close()
	good := rangeServer(testData(16<<10), "ok.bin")
	defer good.Close()
	b, err := m.AddToQueue(context.Background(), bad.URL+"/bad")
	if err != nil {
		t.Fatal(err)
	}
	g, err := m.AddToQueue(context.Background(), good.URL+"/ok")
	if err != nil {
		t.Fatal(err)
	}
	if err = m.StartQueue("main"); err != nil {
		t.Fatal(err)
	}
	waitForStatus(t, m, g.ID, StatusDone, 3*time.Second)
	time.Sleep(600 * time.Millisecond)
	if n := gets.Load(); n != 1 {
		t.Fatalf("rapid retry requests=%d want1", n)
	}
	m.mu.Lock()
	q := m.queueByIDLocked("main")
	at := q.RetryAfter[b.ID]
	m.mu.Unlock()
	if time.Until(at) < 25*time.Second {
		t.Fatalf("missing 30s cooldown: %v", at)
	}
	m.StopQueue("main")
	deadline := time.Now().Add(time.Second)
	for m.Queues()[0].Running && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if m.Queues()[0].Running {
		t.Fatal("stop blocked by cooldown")
	}
	// A manual stop/start does not erase the cooldown.
	if err = m.StartQueue("main"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(250 * time.Millisecond)
	if n := gets.Load(); n != 1 {
		t.Fatalf("restart bypassed cooldown: %d", n)
	}
	closed := make(chan struct{})
	go func() { m.Close(); close(closed) }()
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("Close blocked by cooldown")
	}
}

func TestQueueRetryCooldownPersistsAndScheduledStop(t *testing.T) {
	m := newQueueTestManager(t)
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.Header().Set("Content-Length", "1024")
			return
		}
		w.WriteHeader(500)
	}))
	defer bad.Close()
	d, err := m.AddToQueue(context.Background(), bad.URL)
	if err != nil {
		t.Fatal(err)
	}
	stop := time.Now().Add(time.Second)
	if err = m.ScheduleQueue("main", nil, &stop, 1, 0); err != nil {
		t.Fatal(err)
	}
	if err = m.StartQueue("main"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1600 * time.Millisecond)
	if m.Queues()[0].Running {
		t.Fatal("scheduled stop ignored during cooldown")
	}
	m.mu.Lock()
	at := m.queueByIDLocked("main").RetryAfter[d.ID]
	m.mu.Unlock()
	if at.IsZero() {
		t.Fatal("no persisted cooldown")
	}
	m.Close()
	m2, err := NewManager(m.cfgDir, m.dlDir)
	if err != nil {
		t.Fatal(err)
	}
	defer m2.Close()
	m2.mu.Lock()
	got := m2.queueByIDLocked("main").RetryAfter[d.ID]
	m2.mu.Unlock()
	if !got.Equal(at) {
		t.Fatalf("cooldown lost across restart %v != %v", got, at)
	}
}

func TestQueueHealthyAddedDuringCooldownStartsPromptly(t *testing.T) {
	m := newQueueTestManager(t)
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.Header().Set("Content-Length", "1024")
			return
		}
		w.WriteHeader(500)
	}))
	defer bad.Close()
	b, err := m.AddToQueue(context.Background(), bad.URL)
	if err != nil {
		t.Fatal(err)
	}
	if err = m.StartQueue("main"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		m.mu.Lock()
		at := m.queueByIDLocked("main").RetryAfter[b.ID]
		m.mu.Unlock()
		if !at.IsZero() {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no cooldown")
		}
		time.Sleep(20 * time.Millisecond)
	}
	good := rangeServer(testData(16<<10), "later.bin")
	defer good.Close()
	g, err := m.AddToQueue(context.Background(), good.URL)
	if err != nil {
		t.Fatal(err)
	}
	waitForStatus(t, m, g.ID, StatusDone, 2*time.Second)
}
