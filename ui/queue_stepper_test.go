package ui

import (
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"image"
	"testing"
	"time"
)

func TestQueueStepperBoundsAndExplicitSave(t *testing.T) {
	u, _, _ := queueUI(t)
	for i := 0; i < 15; i++ {
		u.adjustQueueNumber(&u.concurrentEd, 1, 1, 8)
	}
	if u.concurrentEd.Text() != "8" {
		t.Fatal("upper bound", u.concurrentEd.Text())
	}
	for i := 0; i < 15; i++ {
		u.adjustQueueNumber(&u.concurrentEd, -1, 1, 8)
	}
	if u.concurrentEd.Text() != "1" {
		t.Fatal("lower bound", u.concurrentEd.Text())
	}
	u.retriesEd.SetText("٩٩")
	u.adjustQueueNumber(&u.retriesEd, 1, 0, 99)
	if u.retriesEd.Text() != "99" {
		t.Fatal("retry upper bound")
	}
	u.retriesEd.SetText("0")
	u.adjustQueueNumber(&u.retriesEd, -1, 0, 99)
	if u.retriesEd.Text() != "0" {
		t.Fatal("unlimited lower bound")
	}
	u.concurrentEd.SetText("bad")
	u.adjustQueueNumber(&u.concurrentEd, 1, 1, 8)
	if u.concurrentEd.Text() != "bad" || !u.limitsBad {
		t.Fatal("invalid input silently replaced")
	}
	u.concurrentEd.SetText("2")
	u.adjustQueueNumber(&u.concurrentEd, 1, 1, 8)
	if u.activeQueueInfo().MaxConcurrent != 1 {
		t.Fatal("stepper implicitly saved")
	}
	u.applyQueueLimits()
	if u.activeQueueInfo().MaxConcurrent != 3 {
		t.Fatal("explicit save failed")
	}
}

func TestQueueStepperClickHandlers(t *testing.T) {
	u, _, _ := queueUI(t)
	u.schedVisible = true
	var r input.Router
	var ops op.Ops
	n := 0
	frame := func() {
		n++
		ops.Reset()
		g := layout.Context{Ops: &ops, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(906, 580)), Now: time.Unix(0, int64(n)*1e7)}
		u.LayoutPanelWindow(g, "sched", &TitleBar{})
		r.Frame(&ops)
	}
	frame()
	u.concurrentPlus.Click()
	u.retriesPlus.Click()
	frame()
	u.concurrentPlus.Click()
	u.retriesPlus.Click()
	frame()
	if u.concurrentEd.Text() != "3" || u.retriesEd.Text() != "2" {
		t.Fatalf("pending %s/%s", u.concurrentEd.Text(), u.retriesEd.Text())
	}
	if u.activeQueueInfo().MaxConcurrent != 1 {
		t.Fatal("button saved implicitly")
	}
	u.limitsSave.Click()
	frame()
	q := u.activeQueueInfo()
	if q.MaxConcurrent != 3 || q.MaxRetries != 2 {
		t.Fatalf("saved %+v", q)
	}
	u.concurrentMinus.Click()
	u.retriesMinus.Click()
	frame()
	if u.concurrentEd.Text() != "2" || u.retriesEd.Text() != "1" {
		t.Fatal("minus handler")
	}
}
