package ui

import "testing"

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
