package ui

import (
	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"image"
	"testing"
	"time"
)

func TestNumberFieldBlankAreaAcceptsFocus(t *testing.T) {
	u, e := New(nil)
	if e != nil {
		t.Fatal(e)
	}
	var ed widget.Editor
	ed.SingleLine = true
	ed.SetText("1")
	var r input.Router
	var ops op.Ops
	frame := func() {
		ops.Reset()
		g := layout.Context{Ops: &ops, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(100, 60)}, Now: time.Now()}
		u.numberField(&ed)(g)
		r.Frame(&ops)
	}
	frame()
	frame()
	pos := f32.Pt(35, 12)
	r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: pos}, pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos}, pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: pos})
	frame()
	frame()
	if !r.Source().Focused(&ed) {
		t.Fatal("visible blank area did not focus number editor")
	}
}
