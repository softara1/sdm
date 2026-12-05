package ui

import (
	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"image"
	"testing"
	"time"
)

func TestTopMenuPointerRouting(t *testing.T) {
	u, err := New(nil)
	if err != nil {
		t.Fatal(err)
	}
	var r input.Router
	var ops op.Ops
	n := 0
	frame := func() {
		n++
		ops.Reset()
		g := layout.Context{Ops: &ops, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(900, 600)), Now: time.Unix(0, int64(n)*1e7)}
		u.Layout(g, nil, nil)
		r.Frame(&ops)
	}
	move := func(x, y float32) {
		r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(x, y)})
		frame()
		frame()
	}
	click := func(x, y float32) {
		move(x, y)
		r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(x, y)}, pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(x, y)})
		frame()
		frame()
	}
	frame()
	if &u.titleTags[0] == &u.scrimTag {
		t.Fatal("menu tags alias")
	}
	// centre of title i in the displayed bar (Arabic bars hug the right edge)
	c := func(i int) float32 {
		x := u.menuStart
		for _, j := range menuOrder(u.menuRTL) {
			if j == i {
				return float32(x + u.menuWidths[j]/2)
			}
			x += u.menuWidths[j]
		}
		return 0
	}
	move(c(0), 15)
	if u.openMenu != -1 {
		t.Fatalf("hover alone opened a menu: %d", u.openMenu)
	}
	click(c(0), 15)
	if u.openMenu != 0 {
		t.Fatalf("click did not open tasks: %d", u.openMenu)
	}
	click(c(0), 15)
	if u.openMenu != -1 {
		t.Fatalf("second click did not close: %d", u.openMenu)
	}
	click(c(0), 15)
	move(c(1), 15)
	if u.openMenu != 1 {
		t.Fatalf("downloads switch: %d", u.openMenu)
	}
	move(c(2), 15)
	if u.openMenu != 2 {
		t.Fatalf("view switch: %d", u.openMenu)
	}
	move(c(3), 15)
	if u.openMenu != 3 {
		t.Fatalf("help switch: %d", u.openMenu)
	}
	move(float32(u.menuXPos+30), float32(u.menuBarH+18))
	if !u.menuBtns[3][0].Hovered() {
		t.Fatal("Help item hover not routed")
	}
	click(500, 450)
	if u.openMenu != -1 {
		t.Fatalf("outside click: %d", u.openMenu)
	}
	// The View first entry is a visible, real command. Click its dropdown.
	click(c(3), 15)
	before := u.catsHidden
	click(float32(u.menuXPos+30), float32(u.menuBarH+18))
	if u.catsHidden == before {
		t.Fatal("View entry did not run")
	}
	if u.openMenu != -1 {
		t.Fatal("entry did not dismiss dropdown")
	}
}

func TestMenuActionsAreReal(t *testing.T) {
	u, err := New(nil)
	if err != nil {
		t.Fatal(err)
	}
	var ops op.Ops
	g := layout.Context{Ops: &ops}
	u.runMenuItem(g, 0, 3)
	if !u.settingsOpen {
		t.Fatal("settings")
	}
	u.settingsOpen = false
	u.runMenuItem(g, 4, 0)
	if !u.aboutOpen || u.settingsOpen {
		t.Fatal("about must be a separate modal")
	}
	old := u.Dark
	u.runMenuItem(g, 3, 1)
	if u.Dark == old {
		t.Fatal("dark mode")
	}
	lang := u.Lang
	u.runMenuItem(g, 3, 3) // English
	if u.Lang == lang {
		t.Fatal("language")
	}
	exited := false
	u.OnExit = func() { exited = true }
	u.runMenuItem(g, 0, 4)
	if !exited {
		t.Fatal("exit")
	}
}
