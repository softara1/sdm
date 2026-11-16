package engine

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDailyWindowCalendarAndMissedRuns(t *testing.T) {
	loc, e := time.LoadLocation("America/New_York")
	if e != nil {
		t.Fatal(e)
	}
	start := time.Date(2026, 3, 7, 9, 15, 0, 0, loc)
	stop := start.Add(2 * time.Hour)
	q := &Queue{StartAt: &start, StopAt: &stop, RepeatDaily: true, RepeatTimezone: loc.String()}
	advanceDailyQueue(q, start.Add(time.Hour))
	if q.StartAt.Day() != 8 || q.StartAt.Hour() != 9 || q.StopAt.Hour() != 11 {
		t.Fatalf("DST shifted clock: %v %v", q.StartAt, q.StopAt)
	}
	if q.StartAt.Sub(start) != 23*time.Hour {
		t.Fatal("expected calendar day across DST, not 24h")
	}
	now := time.Date(2026, 3, 13, 10, 0, 0, 0, loc)
	advanceDailyQueue(q, now)
	if q.StartAt.Day() != 14 || !q.StartAt.After(now) {
		t.Fatal("missed runs not skipped", q.StartAt)
	}
	// Overnight window keeps its stop on the following date.
	start = time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC)
	stop = time.Date(2027, 1, 1, 1, 0, 0, 0, time.UTC)
	q = &Queue{StartAt: &start, StopAt: &stop, RepeatDaily: true, RepeatTimezone: "UTC"}
	advanceDailyQueue(q, start)
	if q.StartAt.Day() != 1 || q.StartAt.Year() != 2027 || q.StopAt.Day() != 2 {
		t.Fatal("overnight/year boundary", q)
	}
}

func TestDailyRuleValidationAndRestartStopped(t *testing.T) {
	dir := t.TempDir()
	m, e := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if e != nil {
		t.Fatal(e)
	}
	start := time.Now().Add(time.Hour)
	stop := start.Add(time.Hour)
	if e = m.ScheduleQueue("main", &start, &stop, 2, 3); e != nil {
		t.Fatal(e)
	}
	if m.SetQueueDaily("main", true, "bad/timezone") == nil {
		t.Fatal("invalid timezone accepted")
	}
	if e = m.SetQueueDaily("main", true, "Asia/Dubai"); e != nil {
		t.Fatal(e)
	}
	if e = m.StartQueue("main"); e != nil {
		t.Fatal(e)
	}
	m.Close()
	m2, e := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if e != nil {
		t.Fatal(e)
	}
	defer m2.Close()
	q := m2.Queues()[0]
	if q.Running || !q.RepeatDaily || q.RepeatTimezone != "Asia/Dubai" || q.MaxConcurrent != 2 || q.MaxRetries != 3 {
		t.Fatalf("restart policy: %+v", q)
	}
	if e = m2.ScheduleQueue("main", nil, nil, 2, 3); e != nil {
		t.Fatal(e)
	}
	if m2.Queues()[0].RepeatDaily {
		t.Fatal("clearing start did not clear recurrence")
	}
}

func waitDailyNext(t *testing.T, m *Manager) QueueInfo {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		q := m.Queues()[0]
		if q.Running && q.StartAt != nil && q.StartAt.After(time.Now().Add(time.Hour)) {
			return q
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("daily queue did not arm next window: %+v", m.Queues())
	return QueueInfo{}
}

func TestDailyRunsTwoWindowsWithoutRedownloadingCompleted(t *testing.T) {
	m := newQueueTestManager(t)
	srv := rangeServer(testData(4096), "daily.bin")
	defer srv.Close()
	d, e := m.AddToQueue(context.Background(), srv.URL+"/first")
	if e != nil {
		t.Fatal(e)
	}
	start := time.Now().Add(50 * time.Millisecond)
	if e = m.ScheduleQueue("main", &start, nil, 1, 1); e != nil {
		t.Fatal(e)
	}
	if e = m.SetQueueDaily("main", true, "UTC"); e != nil {
		t.Fatal(e)
	}
	if e = m.StartQueue("main"); e != nil {
		t.Fatal(e)
	}
	waitForStatus(t, m, d.ID, StatusDone, time.Second)
	waitDailyNext(t, m)
	next, e := m.AddToQueue(context.Background(), srv.URL+"/second")
	if e != nil {
		t.Fatal(e)
	}
	time.Sleep(100 * time.Millisecond)
	if dstatus(next) != StatusQueued {
		t.Fatal("new file escaped future daily window")
	}
	// Move the next actual window close to now: exercise the real loop twice
	// without pretending that a wall-clock day elapsed in the test.
	start = time.Now().Add(70 * time.Millisecond)
	if e = m.ScheduleQueue("main", &start, nil, 1, 1); e != nil {
		t.Fatal(e)
	}
	waitForStatus(t, m, next.ID, StatusDone, time.Second)
	waitDailyNext(t, m)
	if dstatus(d) != StatusDone || len(m.Snapshot()) != 2 {
		t.Fatal("completed file was reset or duplicated")
	}
	m.StopQueue("main")
	deadline := time.Now().Add(time.Second)
	for m.Queues()[0].Running && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if m.Queues()[0].Running {
		t.Fatal("manual stop did not disarm next window")
	}
}

func TestDailyResumesOnlyScheduledPauses(t *testing.T) {
	m := newQueueTestManager(t)
	m.Segments = 1
	m.Limiter.SetRate(16 * 1024)
	srv := rangeServer(testData(256<<10), "resume.bin")
	defer srv.Close()
	d, e := m.AddToQueue(context.Background(), srv.URL+"/scheduled")
	if e != nil {
		t.Fatal(e)
	}
	start := time.Now().Add(40 * time.Millisecond)
	stop := start.Add(180 * time.Millisecond)
	if e = m.ScheduleQueue("main", &start, &stop, 1, 1); e != nil {
		t.Fatal(e)
	}
	if e = m.SetQueueDaily("main", true, "UTC"); e != nil {
		t.Fatal(e)
	}
	if e = m.StartQueue("main"); e != nil {
		t.Fatal(e)
	}
	waitForStatus(t, m, d.ID, StatusPaused, time.Second)
	waitDailyNext(t, m)
	manual, e := m.AddToQueue(context.Background(), srv.URL+"/manual")
	if e != nil {
		t.Fatal(e)
	}
	manual.setStatus(StatusPaused)
	m.Limiter.SetRate(0)
	start = time.Now().Add(60 * time.Millisecond)
	stop = start.Add(time.Second)
	if e = m.ScheduleQueue("main", &start, &stop, 1, 1); e != nil {
		t.Fatal(e)
	}
	waitForStatus(t, m, d.ID, StatusDone, 2*time.Second)
	if dstatus(manual) != StatusPaused {
		t.Fatal("manually paused file resumed with daily rule")
	}
}

func TestDailyCrashRecoveryDoesNotBypassStoppedQueue(t *testing.T) {
	dir := t.TempDir()
	cfg, dl := filepath.Join(dir, "cfg"), filepath.Join(dir, "dl")
	m, e := NewManager(cfg, dl)
	if e != nil {
		t.Fatal(e)
	}
	srv := rangeServer(testData(4096), "crash.bin")
	defer srv.Close()
	d, e := m.AddToQueue(context.Background(), srv.URL)
	if e != nil {
		t.Fatal(e)
	}
	start := time.Now().Add(time.Hour)
	if e = m.ScheduleQueue("main", &start, nil, 1, 1); e != nil {
		t.Fatal(e)
	}
	if e = m.SetQueueDaily("main", true, "UTC"); e != nil {
		t.Fatal(e)
	}
	m.Close()
	// Simulate a crash snapshot, rather than launching and killing a runner.
	raw, e := os.ReadFile(filepath.Join(cfg, "queue.json"))
	if e != nil {
		t.Fatal(e)
	}
	var saved []map[string]any
	if e = json.Unmarshal(raw, &saved); e != nil {
		t.Fatal(e)
	}
	saved[0]["status"] = "running"
	raw, e = json.Marshal(saved)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(cfg, "queue.json"), raw, 0600); e != nil {
		t.Fatal(e)
	}
	m2, e := NewManager(cfg, dl)
	if e != nil {
		t.Fatal(e)
	}
	defer m2.Close()
	m2.ResumeInterrupted()
	time.Sleep(100 * time.Millisecond)
	if m2.Queues()[0].Running || m2.Snapshot()[0].Status != StatusQueued || m2.Snapshot()[0].ID != d.ID {
		t.Fatalf("queue bypassed by crash resume: %+v", m2.Snapshot())
	}
}

func TestDailyAtomicInvalidEditPreservesPriorRule(t *testing.T) {
	m := newQueueTestManager(t)
	start := time.Now().Add(time.Hour)
	stop := start.Add(time.Hour)
	if e := m.ScheduleQueueDaily("main", &start, &stop, 3, 2, true, "UTC"); e != nil {
		t.Fatal(e)
	}
	if m.ScheduleQueueDaily("main", nil, nil, 1, 0, true, "UTC") == nil {
		t.Fatal("accepted daily without start")
	}
	q := m.Queues()[0]
	if q.MaxConcurrent != 3 || q.MaxRetries != 2 || !q.RepeatDaily || q.StartAt == nil || !q.StartAt.Equal(start) || q.StopAt == nil || !q.StopAt.Equal(stop) {
		t.Fatalf("invalid edit changed rule: %+v", q)
	}
}

func TestDailyManualPauseCancelsScheduledResume(t *testing.T) {
	m := newQueueTestManager(t)
	d := &Download{ID: "schedule-paused", Status: StatusPaused}
	m.mu.Lock()
	m.byID[d.ID] = d
	q := m.defaultQueueLocked()
	q.RepeatDaily = true
	q.RepeatTimezone = "UTC"
	q.IDs = []string{d.ID}
	q.ResumeAtNext = []string{d.ID}
	m.mu.Unlock()
	// The user presses Pause again while the scheduled window is closed.
	// This is an explicit manual pause and must revoke the automatic resume.
	m.Pause(d.ID)
	m.resumeScheduledQueue(q)
	if dstatus(d) != StatusPaused {
		t.Fatal("explicit manual pause was overridden by next daily window")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(q.ResumeAtNext) != 0 {
		t.Fatal("manual pause left a stale resume claim")
	}
}
