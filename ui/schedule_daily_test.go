package ui

import (
	"testing"
	"time"
)

func TestDailyScheduleUIAtomicRuleAndMissingStart(t *testing.T) {
	u, m, _ := queueUI(t)
	if e := m.ConfigureQueue("main", 3, 2); e != nil {
		t.Fatal(e)
	}
	u.schedDaily.Value = true
	u.applySchedule()
	if u.schedErr == "" || u.activeQueueInfo().RepeatDaily || u.activeQueueInfo().Running {
		t.Fatal("daily missing start was accepted")
	}
	u.startEd.SetText("23:58")
	u.stopEd.SetText("00:10")
	u.applySchedule()
	q := u.activeQueueInfo()
	if u.schedErr != "" || !q.RepeatDaily || q.RepeatTimezone != "Local" || q.StartAt == nil || q.StopAt == nil || !q.StopAt.After(*q.StartAt) || q.MaxConcurrent != 3 || q.MaxRetries != 2 {
		t.Fatalf("daily application: %+v error=%s", q, u.schedErr)
	}
	if u.schedLine() == "" {
		t.Fatal("daily rule not visible in status line")
	}
	// The mandatory fields clear after apply. A second Apply must fail
	// rather than silently deleting an already armed daily schedule.
	u.applySchedule()
	q2 := u.activeQueueInfo()
	if u.schedErr == "" || !q2.RepeatDaily || !q2.StartAt.Equal(*q.StartAt) {
		t.Fatal("invalid edit partially changed active rule")
	}
	// Explicit uncheck and clear removes the rule but keeps saved limits.
	u.schedDaily.Value = false
	u.applySchedule()
	q = u.activeQueueInfo()
	if u.schedErr != "" || q.RepeatDaily || q.StartAt != nil || q.StopAt != nil || q.MaxConcurrent != 3 || q.MaxRetries != 2 {
		t.Fatalf("clear rule: %+v", q)
	}
	m.StopQueue("main")
}

func TestNextClockPreservesWallTimeAcrossDST(t *testing.T) {
	loc, e := time.LoadLocation("America/New_York")
	if e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		now      time.Time
		wantDay  int
		wantHour int
	}{
		{time.Date(2026, 3, 7, 23, 30, 0, 0, loc), 8, 9},
		{time.Date(2026, 10, 31, 23, 30, 0, 0, loc), 1, 9},
	} {
		got := nextClock(tc.now, 9, 15)
		if got.Day() != tc.wantDay || got.Hour() != tc.wantHour || got.Minute() != 15 {
			t.Fatalf("wall time shifted from %v to %v", tc.now, got)
		}
	}
}
