package ui

import (
	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"image"
	"math"
	"munazzil/engine"
	"reflect"
	"testing"
	"time"
)

func sortIDs(items []engine.Info) []string {
	var ids []string
	for _, in := range items {
		ids = append(ids, in.ID)
	}
	return ids
}
func TestListSortCopiesAndKeepsStableTies(t *testing.T) {
	items := []engine.Info{{ID: "z", Filename: "z.zip", Size: 30}, {ID: "a", Filename: "A.zip", Size: 10}, {ID: "same", Filename: "a.zip", Size: 10}, {ID: "unknown", Filename: "ملف.zip", Size: -1}}
	original := append([]engine.Info(nil), items...)
	cases := []struct {
		column listSortColumn
		desc   bool
		want   []string
	}{
		{sortOriginal, false, []string{"z", "a", "same", "unknown"}},
		{sortName, false, []string{"a", "same", "z", "unknown"}},
		{sortName, true, []string{"unknown", "z", "a", "same"}},
		{sortSize, false, []string{"a", "same", "z", "unknown"}},
		{sortSize, true, []string{"z", "a", "same", "unknown"}},
	}
	for _, c := range cases {
		got := sortedList(items, c.column, c.desc)
		if !reflect.DeepEqual(sortIDs(got), c.want) {
			t.Fatalf("column %d desc %v: %v", c.column, c.desc, sortIDs(got))
		}
	}
	if !reflect.DeepEqual(items, original) {
		t.Fatal("sorting changed source snapshot")
	}
}
func TestListSortProgressExactLargeNumbersUnknownLast(t *testing.T) {
	items := []engine.Info{{ID: "unknown-done", Size: -1, Status: engine.StatusDone}, {ID: "half", Size: math.MaxInt64 - 1, Done: (math.MaxInt64 - 1) / 2}, {ID: "above-half", Size: math.MaxInt64, Done: math.MaxInt64/2 + 1}, {ID: "zero", Size: 0}, {ID: "empty-done", Size: 0, Status: engine.StatusDone}, {ID: "done", Size: 100, Done: 100, Status: engine.StatusDone}, {ID: "unknown", Size: -1}}
	asc := []string{"zero", "half", "above-half", "empty-done", "done", "unknown-done", "unknown"}
	desc := []string{"empty-done", "done", "above-half", "half", "zero", "unknown-done", "unknown"}
	for _, c := range []struct {
		desc bool
		want []string
	}{{false, asc}, {true, desc}} {
		if got := sortIDs(sortedList(items, sortProgress, c.desc)); !reflect.DeepEqual(got, c.want) {
			t.Fatalf("desc %v got %v", c.desc, got)
		}
	}
}
func TestListSortStatusOrder(t *testing.T) {
	items := []engine.Info{{ID: "done", Status: engine.StatusDone}, {ID: "error", Status: engine.StatusError}, {ID: "paused", Status: engine.StatusPaused}, {ID: "queued", Status: engine.StatusQueued}, {ID: "running", Status: engine.StatusRunning}}
	if got := sortIDs(sortedList(items, sortStatus, false)); !reflect.DeepEqual(got, []string{"running", "queued", "paused", "error", "done"}) {
		t.Fatal(got)
	}
}
func TestListSortHeaderPointerKeepsSelectedIDAndFilter(t *testing.T) {
	for _, lang := range []string{"ar", "en"} {
		u, e := New(nil)
		if e != nil {
			t.Fatal(e)
		}
		u.Lang = lang
		u.catsHidden = true
		items := []engine.Info{{ID: "z", Filename: "z.zip", Size: 30, Status: engine.StatusQueued}, {ID: "a", Filename: "A.zip", Size: 10, Status: engine.StatusDone}}
		u.selectedID = "z"
		var r input.Router
		var ops op.Ops
		frame := func() {
			ops.Reset()
			g := layout.Context{Ops: &ops, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(784, 500)), Now: time.Now()}
			u.Layout(g, items, nil)
			r.Frame(&ops)
		}
		frame()
		frame()
		click := func() {
			pos := f32.Pt(700, 124)
			if lang == "en" {
				pos = f32.Pt(80, 124)
			}
			r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: pos}, pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pos}, pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: pos})
			frame()
			frame()
		}
		click()
		if u.sorting.column != sortName || u.sorting.descending {
			t.Fatalf("%s name header click did not activate sorting: %+v", lang, u.sorting)
		}
		if u.selectedID != "z" || u.selectedInfo() == nil || u.selectedInfo().ID != "z" {
			t.Fatal("sorting changed selected ID")
		}
		click()
		if !u.sorting.descending {
			t.Fatal("second click did not reverse")
		}
		u.searchEd.SetText("z.zip")
		filtered := sortedList(u.filterSnapshot(items), u.sorting.column, u.sorting.descending)
		if len(filtered) != 1 || filtered[0].ID != "z" {
			t.Fatal("sort changed search")
		}
	}
}

func TestListSortVisibleRowsFollowDirection(t *testing.T) {
	for _, lang := range []string{"ar", "en"} {
		for _, desc := range []bool{false, true} {
			u, e := New(nil)
			if e != nil {
				t.Fatal(e)
			}
			u.Lang = lang
			u.catsHidden = true
			u.sorting.column = sortSize
			u.sorting.descending = desc
			items := []engine.Info{{ID: "unknown", Filename: "unknown", Size: -1}, {ID: "large", Filename: "large", Size: 300}, {ID: "small", Filename: "small", Size: 10}}
			var r input.Router
			var ops op.Ops
			frame := func() {
				ops.Reset()
				u.Layout(layout.Context{Ops: &ops, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(784, 500)), Now: time.Now()}, items, nil)
				r.Frame(&ops)
			}
			frame()
			frame()
			x := float32(80)
			if lang == "ar" {
				x = 700
			}
			p := f32.Pt(x, 160)
			r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: p}, pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: p}, pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: p})
			frame()
			frame()
			want := "small"
			if desc {
				want = "large"
			}
			if u.selectedID != want {
				t.Fatalf("%s desc %v first visible %s want %s", lang, desc, u.selectedID, want)
			}
		}
	}
}

func TestRowRightClickOpensContextMenu(t *testing.T) {
	u, e := New(nil)
	if e != nil {
		t.Fatal(e)
	}
	u.Lang = "ar"
	u.catsHidden = true
	items := []engine.Info{{ID: "a", Filename: "a.zip", Size: 10, Status: engine.StatusPaused}}
	var r input.Router
	var ops op.Ops
	frame := func() {
		ops.Reset()
		u.Layout(layout.Context{Ops: &ops, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(784, 500)), Now: time.Now()}, items, nil)
		r.Frame(&ops)
	}
	frame()
	frame()
	p := f32.Pt(400, 160)
	// Right-click selects the row and opens its menu.
	r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: p},
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonSecondary, Position: p},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: p})
	frame()
	frame()
	if u.rowMenuID != "a" {
		t.Fatalf("right-click did not open the row menu, rowMenuID=%q", u.rowMenuID)
	}
	if u.selectedID != "a" {
		t.Fatalf("right-click did not select the row, selectedID=%q", u.selectedID)
	}
	// A left click on the row closes the menu again.
	r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: p},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: p})
	frame()
	frame()
	if u.rowMenuID != "" {
		t.Fatalf("left click did not close the row menu, rowMenuID=%q", u.rowMenuID)
	}
}
