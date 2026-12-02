//go:build inputdiagnostic

package ui

import "testing"

func TestInputDiagnosticUsesUnchangedProductionSaveRules(t *testing.T) {
	u, m, _ := queueUI(t)
	u.concurrentEd.SetText("3")
	u.retriesEd.SetText("2")
	u.applyQueueLimits()
	q := u.activeQueueInfo()
	if u.limitsBad || q.MaxConcurrent != 3 || q.MaxRetries != 2 {
		t.Fatalf("save 3/2: %+v %s", q, u.limitsMsg)
	}
	u.concurrentEd.SetText("9")
	u.applyQueueLimits()
	q = u.activeQueueInfo()
	if !u.limitsBad || q.MaxConcurrent != 3 || q.MaxRetries != 2 {
		t.Fatalf("invalid 9 changed saved values: %+v", q)
	}
	if len(m.Snapshot()) != 0 || q.Running {
		t.Fatal("input check caused download activity")
	}
}
