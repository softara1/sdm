package ui

import (
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"image"
	"testing"
	"time"
)

func TestEmptyListUsesAvailableParagraphWidth(t *testing.T) {
	u, e := New(nil)
	if e != nil {
		t.Fatal(e)
	}
	for _, width := range []int{360, 784, 1060} {
		for _, lang := range []string{"ar", "en"} {
			u.Lang = lang
			var ops op.Ops
			g := layout.Context{Ops: &ops, Now: time.Now(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(width, 240))}
			d := u.listArea(lang == "ar", nil, nil)(g)
			if d.Size.X != width || d.Size.Y != 240 {
				t.Fatalf("empty list lost allocated area %s %d: %+v", lang, width, d)
			}
		}
	}
}
