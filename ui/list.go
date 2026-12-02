package ui

import (
	"fmt"
	"image"
	"io"
	"strings"
	"time"

	"gioui.org/io/clipboard"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"munazzil/engine"
)

// rowH is the fixed table row height: uniform rows keep the vertical
// column rules unbroken, like the reference grid.
const rowH = unit.Dp(24)

// Column widths of the download table (the file column takes the rest).
const (
	colQW     = unit.Dp(28)
	colSizeW2 = unit.Dp(74)
	colStatW2 = unit.Dp(78)
	colLeftW  = unit.Dp(80)
	colRateW  = unit.Dp(78)
	colTryW   = unit.Dp(96)
	colDescW  = unit.Dp(110)
)

type tableCell struct {
	w unit.Dp // 0 = flexed (file column)
	c layout.Widget
}

// tableRowCells8 lays one table line across the classic column set:
// File Name (with a type icon), Q, Size, Status, Time left, Transfer rate,
// Last Try, Description. Logical order, flipped for RTL.
func (u *UI) tableRowCells8(gtx layout.Context, rtl bool, cells ...tableCell) layout.Dimensions {
	rule := func() layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			w, h := gtx.Dp(1), gtx.Dp(rowH)
			defer clip.Rect(image.Rectangle{Max: image.Pt(w, h)}).Push(gtx.Ops).Pop()
			paint.Fill(gtx.Ops, u.pal.sep)
			return layout.Dimensions{Size: image.Pt(w, h)}
		})
	}
	kids := []layout.FlexChild{}
	for i, cl := range cells {
		cl := cl
		var ch layout.FlexChild
		if cl.w == 0 {
			ch = layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.Y = gtx.Dp(rowH)
				gtx.Constraints.Max.Y = gtx.Dp(rowH)
				return layout.Inset{Left: unit.Dp(6), Right: unit.Dp(6)}.Layout(gtx, cl.c)
			})
		} else {
			ch = layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Dp(cl.w)
				gtx.Constraints.Max.X = gtx.Dp(cl.w)
				gtx.Constraints.Min.Y = gtx.Dp(rowH)
				gtx.Constraints.Max.Y = gtx.Dp(rowH)
				return layout.Inset{Left: unit.Dp(5), Right: unit.Dp(5)}.Layout(gtx, cl.c)
			})
		}
		kids = append(kids, ch)
		if i+1 < len(cells) {
			kids = append(kids, rule())
		}
	}
	if rtl {
		kids = reversed(kids)
	}
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
}

// tableHeader is the fixed column header above the scrolling rows.
func (u *UI) tableHeader(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		lbl := func(key string) layout.Widget { return u.lbl(11, u.pal.text, u.t(key), u.align(), 1) }
		h := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return u.tableRowCells8(gtx, rtl,
				tableCell{0, u.sortHeader(sortName, "colFile")},
				tableCell{colQW, lbl("colQ")},
				tableCell{colSizeW2, u.sortHeader(sortSize, "colSize")},
				tableCell{colStatW2, u.sortHeader(sortStatus, "colStatus")},
				tableCell{colLeftW, lbl("colLeft")},
				tableCell{colRateW, lbl("colRate")},
				tableCell{colTryW, lbl("colTry")},
				tableCell{colDescW, lbl("colDesc")},
			)
		})
		sep := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			h := gtx.Dp(1)
			defer clip.Rect(image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, h)}).Push(gtx.Ops).Pop()
			paint.Fill(gtx.Ops, u.pal.sep)
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, h)}
		})
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, h, sep)
	}
}

func (u *UI) downloadRow(gtx layout.Context, rtl bool, in engine.Info, speeds map[string]int64) layout.Dimensions {
	b := u.btns(in.ID)
	// A right-click selects the row and opens its context menu at the
	// cursor, like the reference manager. The menu itself is deferred
	// below so it paints above the rows that follow.
	for {
		ev, ok := gtx.Source.Event(pointer.Filter{Target: &b.rclick, Kinds: pointer.Press})
		if !ok {
			break
		}
		// This Gio version's Filter has no button mask; the row's Clickable
		// ignores non-primary buttons (gesture.Click), so a right press
		// reaches this region untouched and is claimed here.
		if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Press && e.Buttons&pointer.ButtonSecondary != 0 {
			u.selectedID = in.ID
			u.lastClickID = ""
			u.rowMenuID = in.ID
			u.rowMenuPos = image.Pt(int(e.Position.X), int(e.Position.Y)+gtx.Dp(rowH)/2)
			u.openMenu = -1
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	if b.sel.Clicked(gtx) {
		u.rowMenuID = ""
		now := time.Now()
		if u.lastClickID == in.ID && now.Sub(u.lastClickAt) < 500*time.Millisecond {
			// Double click opens the file (or its folder), like the classic managers.
			openDir(in.Dir, in.Filename, in.Status == engine.StatusDone)
			u.lastClickID = ""
		} else {
			u.selectedID = in.ID
			u.lastClickID = in.ID
			u.lastClickAt = now
		}
	}
	frac := float32(0)
	if in.Size > 0 {
		frac = float32(in.Done) / float32(in.Size)
	}
	if in.Status == engine.StatusDone {
		frac = 1
	}

	// Status cell: colored state, running downloads show the percent.
	st, stc := u.statusOf(in.Status)
	switch in.Status {
	case engine.StatusRunning:
		st = fmt.Sprintf("%.2f%%", frac*100)
		stc = u.pal.red
	case engine.StatusDone:
		stc = u.pal.green
	case engine.StatusError:
		stc = u.pal.red
	}

	size := u.t("unknown")
	if in.Size > 0 {
		size = humanBytes(in.Size)
	}
	left := "—"
	rate := "—"
	if in.Status == engine.StatusRunning && speeds[in.ID] > 0 {
		rate = humanBytes(speeds[in.ID]) + "/s"
		if in.Size > 0 {
			left = formatDur(time.Duration((in.Size-in.Done)/speeds[in.ID]) * time.Second)
		}
	}
	try := "—"
	if !in.LastTry.IsZero() {
		try = in.LastTry.Format("Jan 02 15:04")
	}
	desc := in.Desc

	fileCell := func(gtx layout.Context) layout.Dimensions {
		ico := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Right: unit.Dp(5)}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions { return drawPict(gtx, filePict(in.Filename), 16) })
		})
		lbl := layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = 0
			return u.filenameLabel(rtl, in.Filename)(gtx)
		})
		return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, ico, lbl)
	}

	selected := u.selectedID == in.ID
	row := material.Clickable(gtx, &b.sel, func(gtx layout.Context) layout.Dimensions {
		bg := u.pal.bg
		if selected {
			bg = u.pal.cardHi
		}
		return fillRounded(gtx, 4, bg, func(gtx layout.Context) layout.Dimensions {
			return u.tableRowCells8(gtx, rtl,
				tableCell{0, fileCell},
				tableCell{colQW, u.lbl(11, u.pal.muted, "—", u.align(), 1)},
				tableCell{colSizeW2, u.lbl(11, u.pal.text, size, u.align(), 1)},
				tableCell{colStatW2, u.lbl(11, stc, st, u.align(), 1)},
				tableCell{colLeftW, u.lbl(11, u.pal.text, left, u.align(), 1)},
				tableCell{colRateW, u.lbl(11, u.pal.text, rate, u.align(), 1)},
				tableCell{colTryW, u.ltrLabel(10, u.pal.muted, try)},
				tableCell{colDescW, u.lbl(11, u.pal.muted, desc, u.align(), 1)},
			)
		})
	})
	rule := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		h := gtx.Dp(1)
		defer clip.Rect(image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, h)}).Push(gtx.Ops).Pop()
		paint.Fill(gtx.Ops, u.pal.track)
		return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, h)}
	})
	u.deferRowMenu(gtx, in)
	if in.Status != engine.StatusError || in.Err == "" {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.rowHitArea(gtx, b, row) }), rule)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.rowHitArea(gtx, b, row) }),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(12), Right: unit.Dp(12), Bottom: unit.Dp(3)}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					m := op.Record(gtx.Ops)
					dims := u.lbl(10, u.pal.red, u.friendlyErr(in.Err), u.align(), 1)(gtx)
					c := m.Stop()
					max := dims.Size
					if max.X > gtx.Constraints.Max.X {
						max.X = gtx.Constraints.Max.X
					}
					if max.Y > gtx.Constraints.Max.Y {
						max.Y = gtx.Constraints.Max.Y
					}
					defer clip.Rect(image.Rectangle{Max: max}).Push(gtx.Ops).Pop()
					c.Add(gtx.Ops)
					return dims
				})
		}),
		rule,
	)
}

// rowHitArea lays the row and adds the right-click hit region on top of it.
func (u *UI) rowHitArea(gtx layout.Context, b *rowBtns, row layout.Dimensions) layout.Dimensions {
	// Pass-through: the right-click region sees presses without blocking
	// the row's own Clickable underneath (sibling hit areas would
	// otherwise starve it of left clicks).
	pass := pointer.PassOp{}.Push(gtx.Ops)
	area := clip.Rect(image.Rectangle{Max: row.Size}).Push(gtx.Ops)
	event.Op(gtx.Ops, &b.rclick)
	area.Pop()
	pass.Pop()
	return row
}

// deferRowMenu replays this row's open context menu after the whole frame,
// so it paints above the rows below it and escapes the list's clip (the
// same trick the toolbar tooltip uses). rowMenuPos is relative to the
// row's top-left, recorded when the right-click landed.
func (u *UI) deferRowMenu(gtx layout.Context, in engine.Info) {
	if u.rowMenuID != in.ID || u.mgr == nil {
		return
	}
	m := op.Record(gtx.Ops)
	gtx.Constraints.Min = image.Point{}
	off := op.Offset(u.rowMenuPos).Push(gtx.Ops)
	u.rowContextMenu(gtx, in)
	off.Pop()
	c := m.Stop()
	op.Defer(gtx.Ops, c)
}

// rowContextMenu is the row's right-click menu: the actions IDM offers on a
// download, limited to what Munazzil really does. Running rows get Pause,
// finished rows get Open file, everything gets Open folder, Copy link and
// Remove. There is no Properties dialog in Munazzil, so none is offered.
func (u *UI) rowContextMenu(gtx layout.Context, in engine.Info) layout.Dimensions {
	b := u.btns(in.ID)
	type item struct {
		key string
		run func(gtx layout.Context)
	}
	var items []item
	switch in.Status {
	case engine.StatusRunning:
		items = append(items,
			item{"ctxStop", func(gtx layout.Context) { u.mgr.Pause(in.ID) }},
			item{"ctxOpenDir", func(gtx layout.Context) { openDir(in.Dir, in.Filename, false) }})
	case engine.StatusDone:
		items = append(items,
			item{"ctxOpen", func(gtx layout.Context) { openDir(in.Dir, in.Filename, true) }},
			item{"ctxOpenDir", func(gtx layout.Context) { openDir(in.Dir, in.Filename, false) }})
	default: // paused, queued, error: (re)start it
		items = append(items,
			item{"ctxResume", func(gtx layout.Context) { _ = u.mgr.Start(in.ID) }},
			item{"ctxOpenDir", func(gtx layout.Context) { openDir(in.Dir, in.Filename, false) }})
	}
	items = append(items,
		item{"ctxCopyLink", func(gtx layout.Context) {
			gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(in.URL))})
		}},
		item{"ctxDelete", func(gtx layout.Context) { u.mgr.Remove(in.ID, false) }})

	for i, it := range items {
		it := it
		if b.ctx[i].Clicked(gtx) {
			it.run(gtx)
			u.rowMenuID = ""
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	gtx.Constraints.Min.X = gtx.Dp(170)
	return fillRounded(gtx, 6, u.pal.cardHi, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(unit.Dp(1)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return fillRounded(gtx, 5, u.pal.card, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					var kids []layout.FlexChild
					for i, it := range items {
						i, it := i, it
						kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return material.Clickable(gtx, &b.ctx[i], func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx,
									u.lbl(13, u.pal.text, u.t(it.key), u.align(), 1))
							})
						}))
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
				})
			})
		})
	})
}
