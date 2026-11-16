package ui

import (
	"munazzil/engine"
	"path/filepath"
	"testing"
	"time"
)

func queueUI(t *testing.T) (*UI, *engine.Manager, string) {
	t.Helper()
	dir := t.TempDir()
	m, err := engine.NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Close)
	u, err := New(m)
	if err != nil {
		t.Fatal(err)
	}
	u.syncQueueLimits()
	return u, m, dir
}

func TestQueueLimitsSaveAndSchedulePreservesLimits(t *testing.T) {
	u, m, dir := queueUI(t)
	u.concurrentEd.SetText("٣")
	u.retriesEd.SetText("٢")
	u.applyQueueLimits()
	if u.limitsBad {
		t.Fatal(u.limitsMsg)
	}
	q := u.activeQueueInfo()
	if q.MaxConcurrent != 3 || q.MaxRetries != 2 || q.Running {
		t.Fatalf("saved: %+v", q)
	}
	u.startEd.SetText("23:59")
	u.applySchedule()
	if u.schedErr != "" {
		t.Fatal(u.schedErr)
	}
	q = u.activeQueueInfo()
	if q.MaxConcurrent != 3 || q.MaxRetries != 2 || q.StartAt == nil {
		t.Fatalf("schedule reset limits: %+v", q)
	}
	m.StopQueue("main")
	deadline := time.Now().Add(time.Second)
	for u.activeQueueInfo().Running && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	m2, err := engine.NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	defer m2.Close()
	qs := m2.Queues()
	if len(qs) != 1 || qs[0].MaxConcurrent != 3 || qs[0].MaxRetries != 2 {
		t.Fatalf("restart: %+v", qs)
	}
}

func TestQueueLimitsInvalidDoesNotMutate(t *testing.T) {
	u, _, _ := queueUI(t)
	u.concurrentEd.SetText("2")
	u.retriesEd.SetText("4")
	u.applyQueueLimits()
	for _, v := range [][2]string{{"0", "1"}, {"9", "1"}, {"2", "-1"}, {"2", "100"}, {"", "1"}, {"1.5", "1"}, {"+2", "1"}, {"x", "1"}} {
		u.concurrentEd.SetText(v[0])
		u.retriesEd.SetText(v[1])
		u.applyQueueLimits()
		if !u.limitsBad {
			t.Fatalf("accepted %v", v)
		}
		q := u.activeQueueInfo()
		if q.MaxConcurrent != 2 || q.MaxRetries != 4 {
			t.Fatalf("mutated for %v: %+v", v, q)
		}
	}
}

func TestQueueLimitsSwitchAndUnsavedEdits(t *testing.T) {
	u, m, _ := queueUI(t)
	u.concurrentEd.SetText("2")
	u.retriesEd.SetText("4")
	u.applyQueueLimits()
	q2, err := m.CreateQueue("ثانٍ")
	if err != nil {
		t.Fatal(err)
	}
	if err = m.ConfigureQueue(q2.ID, 4, 7); err != nil {
		t.Fatal(err)
	}
	u.concurrentEd.SetText("5")
	u.syncQueueLimits()
	if u.concurrentEd.Text() != "5" {
		t.Fatal("frame erased unsaved edit")
	}
	u.applySchedule() // empty fields clear times, without applying unsaved limits
	if u.activeQueueInfo().MaxConcurrent != 2 {
		t.Fatal("schedule applied unsaved limits")
	}
	u.activeQueue = q2.ID
	u.syncQueueLimits()
	if u.concurrentEd.Text() != "4" || u.retriesEd.Text() != "7" {
		t.Fatal("queue switch did not load saved values")
	}
	u.activeQueue = "main"
	u.syncQueueLimits()
	if u.concurrentEd.Text() != "2" || u.retriesEd.Text() != "4" {
		t.Fatal("queue-specific values lost")
	}
}

func TestQueueNumber(t *testing.T) {
	for s, want := range map[string]int{" ٨ ": 8, "۹۹": 99, "0": 0, "12": 12} {
		n, e := queueNumber(s)
		if e != nil || n != want {
			t.Fatalf("%q: %d %v", s, n, e)
		}
	}
}
