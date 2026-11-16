package ui

import (
	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"image"
	"testing"
	"time"
)

func TestLinkListEditorBlankAreaFocusAndPaste(t *testing.T) {
	for _, initial := range []string{"", "http://127.0.0.1:38419/import.bin"} {
		u, e := New(nil)
		if e != nil {
			t.Fatal(e)
		}
		u.openLinkList(false)
		u.links.editor.SetText(initial)
		var r input.Router
		var ops op.Ops
		frame := func() {
			ops.Reset()
			g := layout.Context{Ops: &ops, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(784, 500)), Now: time.Now()}
			u.Layout(g, nil, nil)
			r.Frame(&ops)
		}
		frame()
		frame()
		pos := f32.Pt(400, 300)
		r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: pos}, pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos}, pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: pos})
		frame()
		frame()
		if !r.Source().Focused(&u.links.editor) {
			t.Fatalf("blank area did not focus editor (initial len %d)", len(initial))
		}
		r.Queue(key.EditEvent{Range: key.Range{Start: len(initial), End: len(initial)}, Text: "https://example.test/pasted"})
		frame()
		frame()
		if u.links.editor.Text() != initial+"https://example.test/pasted" {
			t.Fatal("focused blank area did not receive text")
		}
	}
}
