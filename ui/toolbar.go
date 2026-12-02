package ui

import (
	"image"
	"image/color"
	"io"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// tipBtn is a toolbar button with hover feedback and a delayed tooltip,
// like the classic download-manager bar.
type tipBtn struct {
	btn        widget.Clickable
	hov        bool
	since      time.Time
	flashTip   string
	flashUntil time.Time
}

// pictBtn lays out one big colorful toolbar command: pictogram over a short
// label. Hover raises the tile (highlight + border + slightly larger icon)
// and arms a tooltip; moving away cancels both.
func (u *UI) pictBtn(tb *tipBtn, kind int, label, tip string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		showTip := ""
		if time.Now().Before(tb.flashUntil) {
			showTip = tb.flashTip
			gtx.Execute(op.InvalidateCmd{})
		} else if tb.btn.Hovered() {
			if !tb.hov {
				tb.hov = true
				tb.since = time.Now()
			}
			if time.Since(tb.since) > 450*time.Millisecond {
				showTip = tip
			} else {
				// Keep frames coming until the tooltip delay elapses.
				gtx.Execute(op.InvalidateCmd{})
			}
		} else {
			tb.hov = false
		}
		if showTip != "" {
			// op.Defer replays this after all other ops, at the button's
			// own position: the tooltip floats over the window like the
			// classic managers' hover hints. The horizontal offset is
			// clamped so the tip never runs off the window edge (the
			// toolbar's end buttons sit flush against it).
			mac := op.Record(gtx.Ops)
			// Sized to its text, never the row width.
			gtx.Constraints.Min = image.Point{}
			gtx.Constraints.Max.X = gtx.Dp(unit.Dp(240))
			td := fillRounded(gtx, 4, color.NRGBA{0x22, 0x2A, 0x35, 0xF2}, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(3), Bottom: unit.Dp(3), Left: unit.Dp(7), Right: unit.Dp(7)}.Layout(gtx,
					u.lbl(11, color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF}, showTip, text.Start, 1))
			})
			call := mac.Stop()
			// Inside a Flex row, the constraints a child sees shrink by what
			// earlier children used, so the button's absolute x is the row
			// width (window minus the bar's insets) minus Max.X.
			dx := 0
			absX := (u.winW - gtx.Dp(16)) - gtx.Constraints.Max.X + u.tbShift
			if right := u.winW - gtx.Dp(8); absX+td.Size.X > right {
				dx = right - absX - td.Size.X
			}
			if left := gtx.Dp(4); absX+dx < left {
				dx = left - absX
			}
			outer := op.Record(gtx.Ops)
			st := op.Offset(image.Pt(dx, gtx.Dp(unit.Dp(70)))).Push(gtx.Ops)
			call.Add(gtx.Ops)
			st.Pop()
			op.Defer(gtx.Ops, outer.Stop())
		}
		return material.Clickable(gtx, &tb.btn, func(gtx layout.Context) layout.Dimensions {
			hov := tb.btn.Hovered() || tb.btn.Pressed()
			isz := 40
			if hov {
				isz = 44
			}
			gtx.Constraints.Min = image.Point{}
			w := gtx.Dp(unit.Dp(86))
			mac := func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(5), Bottom: unit.Dp(4), Left: unit.Dp(4), Right: unit.Dp(4)}.Layout(gtx,
					func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return drawPict(gtx, kind, isz) }),
							layout.Rigid(layout.Spacer{Height: unit.Dp(2)}.Layout),
							layout.Rigid(u.lbl(11, u.pal.text, label, 1, 1)),
						)
					})
			}
			gtx.Constraints.Max.X = w
			gtx.Constraints.Min.X = w
			rec := op.Record(gtx.Ops)
			dims := mac(gtx)
			call := rec.Stop()
			if hov {
				rr := clip.UniformRRect(image.Rectangle{Max: dims.Size}, gtx.Dp(unit.Dp(7)))
				st := rr.Push(gtx.Ops)
				paint.Fill(gtx.Ops, u.pal.cardHi)
				paint.FillShape(gtx.Ops, u.pal.accent, clip.Stroke{Path: rr.Path(gtx.Ops), Width: float32(gtx.Dp(unit.Dp(1)))}.Op())
				st.Pop()
			}
			call.Add(gtx.Ops)
			return dims
		})
	}
}

// queueDD identifies which queue dropdown is open (0 none, 1 start, 2 stop).

// toolbar is the big illustrated command bar, ordered like the classic
// managers: Add URL, Resume, Stop, Stop All, Delete, Delete Completed,
// Options, Scheduler, Start Queue (dropdown), Stop Queue (dropdown),
// Grabber, Tell a Friend. Arabic mirrors the order right-to-left.
func (u *UI) toolbar(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		// Actions first.
		if u.tbAdd.btn.Clicked(gtx) {
			u.openAddDialog(gtx)
		}
		if u.tbOptions.btn.Clicked(gtx) {
			u.settingsOpen = !u.settingsOpen
		}
		if u.tbSched.btn.Clicked(gtx) {
			u.schedVisible = !u.schedVisible
		}
		if u.tbStopAll.btn.Clicked(gtx) && u.mgr != nil {
			u.mgr.PauseAll()
		}
		if u.tbDelDone.btn.Clicked(gtx) && u.mgr != nil {
			u.mgr.RemoveCompleted()
		}
		if u.tbStartQ.btn.Clicked(gtx) && u.mgr != nil {
			u.mgr.StartAll()
		}
		if u.tbStopQ.btn.Clicked(gtx) && u.mgr != nil {
			u.mgr.PauseAll()
		}
		if u.tbGrab.btn.Clicked(gtx) {
			u.batchOpen = true
		}
		if u.tbFriend.btn.Clicked(gtx) {
			gtx.Execute(clipboard.WriteCmd{Type: "text/plain", Data: io.NopCloser(strings.NewReader(u.t("friendText")))})
			u.tbFriend.flashTip = u.t("friendCopied")
			u.tbFriend.flashUntil = time.Now().Add(1500 * time.Millisecond)
		}
		if u.tbStartQDD.Clicked(gtx) {
			if u.qDD == 1 {
				u.qDD = 0
			} else {
				u.qDD = 1
			}
		}
		if u.tbStopQDD.Clicked(gtx) {
			if u.qDD == 2 {
				u.qDD = 0
			} else {
				u.qDD = 2
			}
		}
		if sel := u.selectedInfo(); sel != nil && u.mgr != nil {
			switch {
			case u.tbResume.btn.Clicked(gtx):
				_ = u.mgr.Start(sel.ID)
			case u.tbStop.btn.Clicked(gtx):
				u.mgr.Pause(sel.ID)
			case u.tbDelete.btn.Clicked(gtx):
				// Removes the row and Munazzil's own part/state files; the
				// user's downloaded file on disk is never touched.
				u.mgr.Remove(sel.ID, true)
				u.selectedID = ""
			}
		}

		ddArrow := func(b *widget.Clickable) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				return material.Clickable(gtx, b, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: unit.Dp(2), Right: unit.Dp(2), Top: unit.Dp(4)}.Layout(gtx,
						func(gtx layout.Context) layout.Dimensions {
							var p clip.Path
							s := gtx.Dp(unit.Dp(9))
							p.Begin(gtx.Ops)
							p.MoveTo(f32.Pt(0, float32(s)*0.25))
							p.LineTo(f32.Pt(float32(s), float32(s)*0.25))
							p.LineTo(f32.Pt(float32(s)/2, float32(s)*0.85))
							p.Close()
							paint.FillShape(gtx.Ops, u.pal.text, clip.Stroke{Path: p.End(), Width: 1}.Op())
							return layout.Dimensions{Size: image.Pt(s, s)}
						})
				})
			}
		}

		gap := layout.Rigid(layout.Spacer{Width: unit.Dp(2)}.Layout)
		sep := func() layout.FlexChild {
			return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: unit.Dp(5), Right: unit.Dp(5), Top: unit.Dp(6), Bottom: unit.Dp(6)}.Layout(gtx,
					func(gtx layout.Context) layout.Dimensions {
						w, h := gtx.Dp(1), gtx.Dp(44)
						defer clip.Rect(image.Rectangle{Max: image.Pt(w, h)}).Push(gtx.Ops).Pop()
						paint.Fill(gtx.Ops, u.pal.sep)
						return layout.Dimensions{Size: image.Pt(w, h)}
					})
			})
		}
		kids := []layout.FlexChild{
			layout.Rigid(u.pictBtn(&u.tbAdd, pkAddURL, u.t("tbAddURL"), u.t("tipAddURL"))),
			sep(),
			layout.Rigid(u.pictBtn(&u.tbResume, pkResume, u.t("tbResume"), u.t("tipResume"))),
			gap,
			layout.Rigid(u.pictBtn(&u.tbStop, pkStop, u.t("tbStop"), u.t("tipStop"))),
			gap,
			layout.Rigid(u.pictBtn(&u.tbStopAll, pkStopAll, u.t("tbStopAll"), u.t("tipStopAll"))),
			sep(),
			layout.Rigid(u.pictBtn(&u.tbDelete, pkDelete, u.t("tbDelete"), u.t("tipDelete"))),
			gap,
			layout.Rigid(u.pictBtn(&u.tbDelDone, pkDelDone, u.t("tbDelDone"), u.t("tipDelDone"))),
			sep(),
			layout.Rigid(u.pictBtn(&u.tbOptions, pkOptions, u.t("tbOptions"), u.t("tipOptions"))),
			gap,
			layout.Rigid(u.pictBtn(&u.tbSched, pkSched, u.t("tbSched"), u.t("tipSched"))),
			sep(),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(u.pictBtn(&u.tbStartQ, pkStartQ, u.t("tbStartQ"), u.t("tipStartQ"))),
					layout.Rigid(ddArrow(&u.tbStartQDD)),
				)
			}),
			gap,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(u.pictBtn(&u.tbStopQ, pkStopQ, u.t("tbStopQ"), u.t("tipStopQ"))),
					layout.Rigid(ddArrow(&u.tbStopQDD)),
				)
			}),
			sep(),
			layout.Rigid(u.pictBtn(&u.tbGrab, pkGrabber, u.t("tbGrabber"), u.t("tipGrabber"))),
			gap,
			layout.Rigid(u.pictBtn(&u.tbFriend, pkFriend, u.t("tbFriend"), u.t("tipFriend"))),
		}
		if rtl {
			kids = reversed(kids)
		}
		return boxed(gtx, 0, u.pal.card, u.pal.sep, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(2), Left: unit.Dp(8), Right: unit.Dp(8)}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					flex := func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
					}
					if !rtl {
						u.tbShift = 0
						return flex(gtx)
					}
					// Arabic: the buttons pack against the right edge, under
					// the right-most menu title (add link first from the right).
					full := gtx.Constraints.Max.X
					return layout.E.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						d := flex(gtx)
						u.tbShift = full - d.Size.X
						return d
					})
				})
		})
	}
}

// queueDropdown lists the queues for the Start/Stop Queue arrows.
func (u *UI) queueDropdown(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		qs := u.allQueues()
		if u.qDDBtns == nil {
			u.qDDBtns = map[string]*widget.Clickable{}
		}
		rows := []layout.FlexChild{}
		for _, q := range qs {
			q := q
			b := u.qDDBtns[q.ID]
			if b == nil {
				b = &widget.Clickable{}
				u.qDDBtns[q.ID] = b
			}
			if b.Clicked(gtx) && u.mgr != nil {
				if u.qDD == 1 {
					_ = u.mgr.StartQueue(q.ID)
				} else if u.qDD == 2 {
					u.mgr.StopQueue(q.ID)
				}
				u.qDD = 0
			}
			rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return material.Clickable(gtx, b, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: unit.Dp(7), Bottom: unit.Dp(7), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx,
						u.lbl(12, u.pal.text, q.Name, u.align(), 1))
				})
			}))
		}
		if len(rows) == 0 {
			rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(10)).Layout(gtx, u.lbl(12, u.pal.muted, u.t("noQueues"), u.align(), 1))
			}))
		}
		gtx.Constraints.Min.X = gtx.Dp(150)
		return fillRounded(gtx, 8, u.pal.card, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
		})
	}
}
