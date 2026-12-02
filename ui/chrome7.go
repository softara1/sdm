package ui

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"io"
	"path/filepath"
	"strings"

	"gioui.org/f32"
	"gioui.org/gesture"
	"gioui.org/io/clipboard"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"munazzil/engine"
)

const (
	menuW     = unit.Dp(176)
	menuItemH = unit.Dp(22)
)

func (u *UI) hairline(gtx layout.Context, c color.NRGBA) layout.Dimensions {
	h := gtx.Dp(1)
	w := gtx.Constraints.Max.X
	paint.FillShape(gtx.Ops, c, clip.Rect(image.Rectangle{Max: image.Pt(w, h)}).Op())
	return layout.Dimensions{Size: image.Pt(w, h)}
}

// drawLogo paints the app mark (same as the title bar) at size dp.
func (u *UI) drawLogo(gtx layout.Context, dp int) layout.Dimensions {
	s := gtx.Dp(unit.Dp(dp))
	paint.FillShape(gtx.Ops, u.pal.accent, clip.UniformRRect(image.Rectangle{Max: image.Pt(s, s)}, s/4).Op(gtx.Ops))
	f := float32(s)
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(f*0.5, f*0.2))
	p.LineTo(f32.Pt(f*0.5, f*0.68))
	p.MoveTo(f32.Pt(f*0.3, f*0.5))
	p.LineTo(f32.Pt(f*0.5, f*0.7))
	p.LineTo(f32.Pt(f*0.7, f*0.5))
	p.MoveTo(f32.Pt(f*0.28, f*0.82))
	p.LineTo(f32.Pt(f*0.72, f*0.82))
	paint.FillShape(gtx.Ops, u.pal.onAccent, clip.Stroke{Path: p.End(), Width: f * 0.1}.Op())
	return layout.Dimensions{Size: image.Pt(s, s)}
}

// rowContextMenu is the row's right-click menu in IDM's compact shape:
// narrow, small items, separators between groups, greyed items for the
// things Munazzil does not do (yet).
func (u *UI) rowContextMenu(gtx layout.Context, in engine.Info) layout.Dimensions {
	b := u.btns(in.ID)
	type item struct {
		key      string
		run      func(gtx layout.Context)
		disabled bool
		sepAfter bool
	}
	done := in.Status == engine.StatusDone
	running := in.Status == engine.StatusRunning
	items := []item{
		{"ctxOpen", func(gtx layout.Context) { openDir(in.Dir, in.Filename, true) }, !done, false},
		{"ctxOpenWith", func(gtx layout.Context) { popupOpenWith(filepath.Join(in.Dir, in.Filename)) }, !done, false},
		{"ctxOpenDir", func(gtx layout.Context) { openDir(in.Dir, in.Filename, false) }, false, true},
		{"ctxMove", nil, true, false},
		{"ctxRedl", func(gtx layout.Context) { _, _ = u.mgr.ReDownload(context.Background(), in.ID) }, false, false},
		{"ctxResume", func(gtx layout.Context) { _ = u.mgr.Start(in.ID) }, running || done, false},
		{"ctxStop", func(gtx layout.Context) { u.mgr.Pause(in.ID) }, !running, false},
		{"ctxUpdate", nil, true, true},
		{"ctxCopyLink", func(gtx layout.Context) {
			gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(in.URL))})
		}, false, false},
		{"ctxDelete", func(gtx layout.Context) { u.mgr.Remove(in.ID, false) }, false, false},
		{"ctxAddQ", nil, true, true},
		{"ctxProps", func(gtx layout.Context) { u.propsID = in.ID }, false, false},
	}
	for i, it := range items {
		if it.disabled || it.run == nil {
			continue
		}
		if b.ctx[i].Clicked(gtx) {
			it.run(gtx)
			u.rowMenuID = ""
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	w := gtx.Dp(menuW)
	gtx.Constraints.Min = image.Point{}
	gtx.Constraints.Max.X = w
	gtx.Constraints.Min.X = w
	return fillRounded(gtx, 3, u.pal.sep, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(unit.Dp(1)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return fillRounded(gtx, 2, u.pal.card, func(gtx layout.Context) layout.Dimensions {
				var kids []layout.FlexChild
				for i, it := range items {
					i, it := i, it
					kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						col := u.pal.text
						if it.disabled {
							col = color.NRGBA{R: 0x9A, G: 0xA3, B: 0xAF, A: 0xFF}
						}
						inner := func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return layout.Inset{Top: unit.Dp(3), Bottom: unit.Dp(3), Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx,
								u.lbl(12, col, u.t(it.key), u.align(), 1))
						}
						if it.disabled {
							return inner(gtx)
						}
						hov := b.ctx[i].Hovered()
						return b.ctx[i].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							if hov {
								m := op.Record(gtx.Ops)
								d := inner(gtx)
								c := m.Stop()
								paint.FillShape(gtx.Ops, u.pal.cardHi, clip.Rect(image.Rectangle{Max: d.Size}).Op())
								c.Add(gtx.Ops)
								return d
							}
							return inner(gtx)
						})
					}))
					if it.sepAfter {
						kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(2), Left: unit.Dp(4), Right: unit.Dp(4)}.Layout(gtx,
								func(gtx layout.Context) layout.Dimensions { return u.hairline(gtx, u.pal.sep) })
						}))
					}
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
			})
		})
	})
}

// dlgDrag is the move state of one overlay dialog: the user can drag it
// anywhere by its background, title and dead space (controls keep clicks).
type dlgDrag struct {
	g     gesture.Drag
	off   image.Point
	start f32.Point
}

// movableCenter centers a dialog and lets the user drag it anywhere by its
// background, title and dead space (the controls on it keep their clicks).
// key names the dialog so each one remembers where it was left.
func (u *UI) movableCenter(gtx layout.Context, key string, inner layout.Widget) layout.Dimensions {
	if u.dlgDrags == nil {
		u.dlgDrags = map[string]*dlgDrag{}
	}
	dd := u.dlgDrags[key]
	if dd == nil {
		dd = &dlgDrag{}
		u.dlgDrags[key] = dd
	}
	var last *pointer.Event
	for {
		ev, ok := dd.g.Update(gtx.Metric, gtx.Source, gesture.Both)
		if !ok {
			break
		}
		e := ev
		switch ev.Kind {
		case pointer.Press:
			dd.start = ev.Position
		case pointer.Drag:
			last = &e
		}
	}
	if last != nil {
		dd.off = dd.off.Add(image.Pt(int(last.Position.X-dd.start.X), int(last.Position.Y-dd.start.Y)))
	}
	maxX, maxY := gtx.Constraints.Max.X, gtx.Constraints.Max.Y
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		m := op.Record(gtx.Ops)
		dims := layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				defer clip.Rect{Max: gtx.Constraints.Min}.Push(gtx.Ops).Pop()
				dd.g.Add(gtx.Ops)
				return layout.Dimensions{Size: gtx.Constraints.Min}
			}),
			layout.Stacked(inner),
		)
		c := m.Stop()
		// keep part of the dialog on screen
		lx, ly := (maxX-dims.Size.X)/2, (maxY-dims.Size.Y)/2
		hx, hy := lx+dims.Size.X/2, ly+dims.Size.Y/2
		dd.off.X = max(-hx, min(dd.off.X, hx))
		dd.off.Y = max(-ly, min(dd.off.Y, hy))
		defer op.Offset(dd.off).Push(gtx.Ops).Pop()
		c.Add(gtx.Ops)
		return dims
	})
}

// modalFrame centers a bordered dialog of width dp over a dimmed backdrop.
func (u *UI) modalFrame(gtx layout.Context, tag event.Tag, dp int, body layout.Widget) layout.Dimensions {
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
			event.Op(gtx.Ops, tag)
			paint.Fill(gtx.Ops, color.NRGBA{A: 90})
			return layout.Dimensions{Size: gtx.Constraints.Max}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = gtx.Constraints.Max
			return u.movableCenter(gtx, fmt.Sprintf("%p", tag), func(gtx layout.Context) layout.Dimensions {
				w := min(gtx.Dp(unit.Dp(dp)), gtx.Constraints.Max.X-gtx.Dp(24))
				gtx.Constraints.Min.X = w
				gtx.Constraints.Max.X = w
				return fillRounded(gtx, 4, u.pal.sep, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(unit.Dp(1)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return fillRounded(gtx, 3, u.pal.card, body)
					})
				})
			})
		}),
	)
}

// groupBox is IDM's framed box with a caption.
func (u *UI) groupBox(title string, h int, body layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: unit.Dp(12), Right: unit.Dp(12), Bottom: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return fillRounded(gtx, 3, u.pal.sep, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(1)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return fillRounded(gtx, 2, u.pal.bg, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							var kids []layout.FlexChild
							if title != "" {
								kids = append(kids, layout.Rigid(u.lbl(12, u.pal.muted, title, u.align(), 1)),
									layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout))
							}
							kids = append(kids, layout.Rigid(body))
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
						})
					})
				})
			})
		})
	}
}

// linkLabel is an underlined blue link.
func (u *UI) linkLabel(b *widget.Clickable, s string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return b.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = 0
			d := u.ltrLabel(12, u.pal.sky, s)(gtx)
			y := d.Size.Y - gtx.Dp(2)
			paint.FillShape(gtx.Ops, u.pal.sky, clip.Rect(image.Rect(0, y, d.Size.X, y+gtx.Dp(1))).Op())
			return d
		})
	}
}

func (u *UI) dlgBtn(b *widget.Clickable, s string, wdp int) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Dp(unit.Dp(wdp))
		gtx.Constraints.Max.X = gtx.Constraints.Min.X
		bg := u.pal.cardHi
		if b.Hovered() {
			bg = u.pal.track
		}
		return b.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return fillRounded(gtx, 3, u.pal.sep, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(1)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return fillRounded(gtx, 2, bg, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4)}.Layout(gtx, u.lbl(12, u.pal.text, s, text.Middle, 1))
					})
				})
			})
		})
	}
}

// aboutDialog is IDM's About structure with Munazzil's own content.
func (u *UI) aboutDialog() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if u.aboutClose.Clicked(gtx) {
			u.aboutOpen = false
			gtx.Execute(op.InvalidateCmd{})
		}
		if u.aboutVisit.Clicked(gtx) || u.aboutSupport.Clicked(gtx) || u.aboutUpd.Clicked(gtx) {
			openURL(SudanNetURL)
		}
		for {
			ev, ok := gtx.Event(key.Filter{Name: key.NameEscape})
			if !ok {
				break
			}
			if e, ok := ev.(key.Event); ok && e.State == key.Press {
				u.aboutOpen = false
			}
		}
		for {
			_, ok := gtx.Event(pointer.Filter{Target: &u.aboutTag, Kinds: pointer.Press | pointer.Release | pointer.Move | pointer.Scroll})
			if !ok {
				break
			}
		}
		if !u.aboutOpen {
			return layout.Dimensions{}
		}
		rtl := u.Lang == "ar"
		gap := func(h int) layout.FlexChild { return layout.Rigid(layout.Spacer{Height: unit.Dp(h)}.Layout) }
		return u.modalFrame(gtx, &u.aboutTag, 440, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			logo := layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.drawLogo(gtx, 52) })
			names := layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(u.lbl(22, u.pal.text, map[bool]string{true: "منزّل Munazzil", false: "Munazzil"}[rtl], text.Middle, 1)),
					layout.Rigid(u.lbl(12, u.pal.muted, u.t("abVersion"), text.Middle, 1)))
			})
			headRow := func(gtx layout.Context) layout.Dimensions {
				sp := layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout)
				if rtl {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, names, sp, logo)
				}
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, logo, sp, names)
			}
			linkRow := func(lab string, b *widget.Clickable, tip bool) layout.FlexChild {
				return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					l := layout.Rigid(u.lbl(12, u.pal.text, lab, u.align(), 1))
					sp := layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout)
					lk := layout.Rigid(u.linkLabel(b, SudanNetURL))
					var d layout.Dimensions
					if rtl {
						d = layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceStart}.Layout(gtx, lk, sp, l)
					} else {
						d = layout.Flex{Axis: layout.Horizontal}.Layout(gtx, l, sp, lk)
					}
					if tip && b.Hovered() {
						m := op.Record(gtx.Ops)
						off := op.Offset(image.Pt(gtx.Dp(120), d.Size.Y)).Push(gtx.Ops)
						fillRounded(gtx, 2, u.pal.sep, func(gtx layout.Context) layout.Dimensions {
							return layout.UniformInset(unit.Dp(1)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return fillRounded(gtx, 1, color.NRGBA{0xFF, 0xFF, 0xE1, 0xFF}, func(gtx layout.Context) layout.Dimensions {
									return layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(2), Left: unit.Dp(6), Right: unit.Dp(6)}.Layout(gtx,
										u.lbl(11, color.NRGBA{0x20, 0x20, 0x20, 0xFF}, u.t("abTip"), text.Start, 1))
								})
							})
						})
						off.Pop()
						op.Defer(gtx.Ops, m.Stop())
					}
					return d
				})
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx,
						u.lbl(11, u.pal.muted, u.t("about"), u.align(), 1))
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.hairline(gtx, u.pal.sep) }),
				gap(10),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx, headRow)
				}),
				gap(8),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Center.Layout(gtx, u.dlgBtn(&u.aboutUpd, u.t("abUpdate"), 150))
				}),
				gap(10),
				layout.Rigid(u.groupBox(u.t("abLicTitle"), 0, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(u.lbl(12, u.pal.text, u.t("abLic1"), u.align(), 1)),
						layout.Rigid(u.lbl(12, u.pal.text, u.t("abLic2"), u.align(), 1)),
						layout.Rigid(u.lbl(12, u.pal.text, u.t("abLic3"), u.align(), 1)))
				})),
				layout.Rigid(u.groupBox(u.t("abNoteTitle"), 0, u.lbl(12, u.pal.text, u.t("abNote"), u.align(), 5))),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: unit.Dp(14), Right: unit.Dp(14), Bottom: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx, linkRow(u.t("abSite"), &u.aboutVisit, true), gap(4), linkRow(u.t("abSupport"), &u.aboutSupport, false))
					})
				}),
				gap(4),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx,
						u.ltrLabel(11, u.pal.text, "Copyright © 2026 Sudan Net Team. MIT license."))
				}),
				gap(10),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Center.Layout(gtx, u.dlgBtn(&u.aboutClose, u.t("abClose"), 110))
				}),
				gap(10),
			)
		})
	}
}

// propsDialog is the simple file-info dialog behind the menu's Properties.
func (u *UI) propsDialog(snap []engine.Info) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if u.propsClose.Clicked(gtx) {
			u.propsID = ""
		}
		for {
			ev, ok := gtx.Event(key.Filter{Name: key.NameEscape})
			if !ok {
				break
			}
			if e, ok := ev.(key.Event); ok && e.State == key.Press {
				u.propsID = ""
			}
		}
		for {
			_, ok := gtx.Event(pointer.Filter{Target: &u.propsTag, Kinds: pointer.Press | pointer.Release | pointer.Move | pointer.Scroll})
			if !ok {
				break
			}
		}
		var in *engine.Info
		for i := range snap {
			if snap[i].ID == u.propsID {
				in = &snap[i]
			}
		}
		if in == nil {
			u.propsID = ""
			return layout.Dimensions{}
		}
		rtl := u.Lang == "ar"
		st, _ := u.statusOf(in.Status)
		sz := u.t("unknown")
		if in.Size > 0 {
			sz = humanBytes(in.Size)
		}
		row := func(k, v string) layout.FlexChild {
			return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				l := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Dp(70)
					return u.lbl(12, u.pal.muted, k, u.align(), 1)(gtx)
				})
				val := layout.Flexed(1, u.lbl(12, u.pal.text, v, u.align(), 2))
				if rtl {
					return layout.Flex{}.Layout(gtx, val, l)
				}
				return layout.Flex{}.Layout(gtx, l, val)
			})
		}
		return u.modalFrame(gtx, &u.propsTag, 420, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx,
						u.lbl(11, u.pal.muted, u.t("propsTitle"), u.align(), 1))
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.hairline(gtx, u.pal.sep) }),
				layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
				layout.Rigid(u.groupBox("", 0, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical, Spacing: layout.SpaceEnd}.Layout(gtx,
						row(u.t("propName"), in.Filename),
						row(u.t("propURL"), in.URL),
						row(u.t("propDir"), in.Dir),
						row(u.t("propSize"), sz),
						row(u.t("propStatus"), fmt.Sprint(st)))
				})),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Center.Layout(gtx, u.dlgBtn(&u.propsClose, u.t("abClose"), 110))
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
			)
		})
	}
}

// LayoutPanelWindow draws a standalone dialog window (settings, scheduler):
// its own OS window with the app title bar (draggable, with a close X), the
// page in a scroll area and an OK/Cancel row, mirrored for Arabic.
func (u *UI) LayoutPanelWindow(gtx layout.Context, kind string, tb *TitleBar) system.Action {
	u.layoutMu.Lock()
	defer u.layoutMu.Unlock()
	rtl := u.Lang == "ar"
	open := &u.settingsOpen
	ok, cancel := &u.settingsOK, &u.settingsCancel
	scroll := &u.settingsScroll
	page := u.settingsPanelInner(rtl)
	if kind == "sched" {
		open = &u.schedVisible
		ok, cancel = &u.schedOK, &u.schedCancel
		scroll = &u.schedScroll
		page = u.queueRow(rtl)
	}
	if ok.Clicked(gtx) || cancel.Clicked(gtx) {
		*open = false
	}
	for {
		ev, evok := gtx.Event(key.Filter{Name: key.NameEscape})
		if !evok {
			break
		}
		if e, k := ev.(key.Event); k && e.State == key.Press {
			*open = false
		}
	}
	var acts system.Action
	paint.FillShape(gtx.Ops, u.pal.bg, clip.Rect{Max: gtx.Constraints.Max}.Op())
	layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			d, a := tb.Layout(gtx, u, u.PanelTitle(kind), PanelActions)
			acts = a
			return d
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			scroll.Axis = layout.Vertical
			return material.List(u.Th, scroll).Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
				return layout.UniformInset(unit.Dp(8)).Layout(gtx, page)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.hairline(gtx, u.pal.sep) }),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			kids := []layout.FlexChild{
				layout.Rigid(u.dlgBtn(ok, u.t("ok"), 110)),
				layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
				layout.Rigid(u.dlgBtn(cancel, u.t("cancel"), 110)),
			}
			if rtl {
				kids[0], kids[2] = kids[2], kids[0]
			}
			return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, kids...)
				})
			})
		}),
	)
	return acts
}
