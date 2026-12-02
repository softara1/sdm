package ui

import (
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"image"
	"testing"
	"time"
)

// This checks focused-editor text delivery in the actual row. It deliberately
// does not claim Windows focus/pointer injection has been verified.
func TestQueueLimitsFocusedEditorText(t *testing.T) {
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
	frame()
	r.Source().Execute(key.FocusCmd{Tag: &u.concurrentEd})
	frame()
	if !r.Source().Focused(&u.concurrentEd) {
		t.Fatal("concurrent focus command failed")
	}
	r.Queue(key.EditEvent{Range: key.Range{Start: 0, End: 1}, Text: "3"})
	frame()
	frame()
	if u.concurrentEd.Text() != "3" {
		t.Fatalf("concurrent text %q", u.concurrentEd.Text())
	}
	r.Source().Execute(key.FocusCmd{Tag: &u.retriesEd})
	frame()
	if !r.Source().Focused(&u.retriesEd) {
		t.Fatal("retry focus command failed")
	}
	r.Queue(key.EditEvent{Range: key.Range{Start: 0, End: 1}, Text: "2"})
	frame()
	frame()
	if u.retriesEd.Text() != "2" {
		t.Fatalf("retry text %q", u.retriesEd.Text())
	}
	u.limitsSave.Click()
	frame()
	q := u.activeQueueInfo()
	if q.MaxConcurrent != 3 || q.MaxRetries != 2 {
		t.Fatalf("saved %+v", q)
	}
}
