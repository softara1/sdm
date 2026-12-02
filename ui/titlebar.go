package ui

import (
	"image"
	"image/color"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	"munazzil/engine"
)

// TitleBar is the window's own title bar. The system bar always puts the
// title on the left and the buttons on the right, even in an Arabic app, so
// the windows are undecorated and this bar mirrors with the language: in
// Arabic the app name and icon sit at the visual right and minimize /
// maximize / close at the visual left; in English it is the usual layout.
type TitleBar struct {
	Deco widget.Decorations
	// DoubleClicked is set for one frame when the title area was double-clicked.
	DoubleClicked bool
	dbl           struct{ identity byte }
	lastPress     time.Duration
}

const titleBarH = 34

// SetMaximized tells the bar which maximize/restore glyph to show.
func (t *TitleBar) SetMaximized(m bool) { t.Deco.Maximized = m }

// Layout draws the bar and returns the window actions the user clicked.
func (t *TitleBar) Layout(gtx layout.Context, u *UI, title string, acts system.Action) (layout.Dimensions, system.Action) {
	rtl := u.Lang == "ar"
	pal := u.pal
	got := t.Deco.Update(gtx)
	t.DoubleClicked = false
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &t.dbl, Kinds: pointer.Press})
		if !ok {
			break
		}
		if e, k := ev.(pointer.Event); k && e.Kind == pointer.Press {
			if t.lastPress != 0 && e.Time-t.lastPress < 450*time.Millisecond {
				t.DoubleClicked = true
				t.lastPress = 0
			} else {
				t.lastPress = e.Time
			}
		}
	}
	h := gtx.Dp(unit.Dp(titleBarH))
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = h, h
	paint.FillShape(gtx.Ops, pal.card, clip.Rect{Max: image.Pt(gtx.Constraints.Max.X, h)}.Op())
	// hairline under the bar
	paint.FillShape(gtx.Ops, pal.sep, clip.Rect{Min: image.Pt(0, h-1), Max: image.Pt(gtx.Constraints.Max.X, h)}.Op())

	btn := func(a system.Action) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if acts&a == 0 && !(a == system.ActionMaximize && acts&system.ActionUnmaximize != 0) {
				return layout.Dimensions{}
			}
			c := t.Deco.Clickable(a)
			w := gtx.Dp(unit.Dp(46))
			return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				sz := image.Pt(w, h-1)
				if c.Hovered() {
					bg := pal.cardHi
					if a == system.ActionClose {
						bg = color.NRGBA{0xE8, 0x11, 0x23, 0xFF}
					}
					paint.FillShape(gtx.Ops, bg, clip.Rect{Max: sz}.Op())
				}
				col := pal.text
				if a == system.ActionClose && c.Hovered() {
					col = color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF}
				}
				cx, cy := float32(sz.X)/2, float32(sz.Y)/2
				g := float32(gtx.Dp(unit.Dp(5)))
				var p clip.Path
				p.Begin(gtx.Ops)
				switch a {
				case system.ActionMinimize:
					p.MoveTo(f32.Pt(cx-g, cy))
					p.LineTo(f32.Pt(cx+g, cy))
				case system.ActionMaximize:
					if t.Deco.Maximized {
						p.MoveTo(f32.Pt(cx-g+2, cy-g))
						p.LineTo(f32.Pt(cx+g, cy-g))
						p.LineTo(f32.Pt(cx+g, cy+g-2))
						p.MoveTo(f32.Pt(cx-g, cy-g+2))
						p.LineTo(f32.Pt(cx+g-2, cy-g+2))
						p.LineTo(f32.Pt(cx+g-2, cy+g))
						p.LineTo(f32.Pt(cx-g, cy+g))
						p.Close()
					} else {
						p.MoveTo(f32.Pt(cx-g, cy-g))
						p.LineTo(f32.Pt(cx+g, cy-g))
						p.LineTo(f32.Pt(cx+g, cy+g))
						p.LineTo(f32.Pt(cx-g, cy+g))
						p.Close()
					}
				default: // close
					p.MoveTo(f32.Pt(cx-g, cy-g))
					p.LineTo(f32.Pt(cx+g, cy+g))
					p.MoveTo(f32.Pt(cx+g, cy-g))
					p.LineTo(f32.Pt(cx-g, cy+g))
				}
				paint.FillShape(gtx.Ops, col, clip.Stroke{Path: p.End(), Width: 1.3 * gtx.Metric.PxPerDp}.Op())
				return layout.Dimensions{Size: sz}
			})
		})
	}
	logo := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		s := gtx.Dp(unit.Dp(18))
		paint.FillShape(gtx.Ops, pal.accent, clip.UniformRRect(image.Rectangle{Max: image.Pt(s, s)}, s/4).Op(gtx.Ops))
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
		paint.FillShape(gtx.Ops, pal.onAccent, clip.Stroke{Path: p.End(), Width: f * 0.1}.Op())
		return layout.Dimensions{Size: image.Pt(s, s)}
	})
	sp := layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout)
	titleW := func(gtx layout.Context) layout.Dimensions {
		mv := t.Deco.LayoutMove(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			gtx.Constraints.Min.Y = h - 1
			gtx.Constraints.Max.Y = h - 1
			al := layout.W
			ins := layout.Inset{Left: unit.Dp(10)}
			if rtl {
				al = layout.E
				ins = layout.Inset{Right: unit.Dp(10)}
			}
			return al.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return ins.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					kids := []layout.FlexChild{logo, sp, layout.Rigid(u.lbl(13, pal.text, title, text.Start, 1))}
					if rtl {
						kids = []layout.FlexChild{layout.Rigid(u.lbl(13, pal.text, title, text.End, 1)), sp, logo}
					}
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
				})
			})
		})
		// pass-through area: sees presses (for the double-click) while the
		// drag handler underneath still gets them.
		st := clip.Rect{Max: mv.Size}.Push(gtx.Ops)
		ps := pointer.PassOp{}.Push(gtx.Ops)
		event.Op(gtx.Ops, &t.dbl)
		ps.Pop()
		st.Pop()
		return mv
	}
	btns := func(gtx layout.Context) layout.Dimensions {
		order := []system.Action{system.ActionMinimize, system.ActionMaximize, system.ActionClose}
		if rtl {
			// mirrored: close sits at the far visual left
			order = []system.Action{system.ActionClose, system.ActionMaximize, system.ActionMinimize}
		}
		var kids []layout.FlexChild
		for _, a := range order {
			kids = append(kids, btn(a))
		}
		return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, kids...)
	}
	var d layout.Dimensions
	if rtl {
		d = layout.Flex{Axis: layout.Horizontal}.Layout(gtx, layout.Rigid(btns), layout.Flexed(1, titleW))
	} else {
		d = layout.Flex{Axis: layout.Horizontal}.Layout(gtx, layout.Flexed(1, titleW), layout.Rigid(btns))
	}
	d.Size.Y = h
	return d, got
}

// WindowActions are the buttons of the main window's bar.
const WindowActions = system.ActionMinimize | system.ActionMaximize | system.ActionClose

// PopupActions are the buttons of the small download windows.
const PopupActions = system.ActionMinimize | system.ActionClose

// PanelActions are the buttons of the dialog windows (settings, scheduler):
// a close X only, like IDM's Options dialog.
const PanelActions = system.ActionClose

// LayoutWithBar draws the title bar above the whole UI.
func (u *UI) LayoutWithBar(gtx layout.Context, snap []engine.Info, speeds map[string]int64, tb *TitleBar, title string) system.Action {
	u.layoutMu.Lock()
	defer u.layoutMu.Unlock()
	var acts system.Action
	layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			d, a := tb.Layout(gtx, u, title, WindowActions)
			acts = a
			return d
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
			return u.Layout(gtx, snap, speeds)
		}),
	)
	return acts
}

// LayoutWithBar draws the popup under its own title bar.
func (p *Popup) LayoutWithBar(gtx layout.Context, snap []engine.Info, tb *TitleBar) system.Action {
	var acts system.Action
	layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			d, a := tb.Layout(gtx, p.pu, PopupTitle, PopupActions)
			acts = a
			return d
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
			return p.Layout(gtx, snap)
		}),
	)
	return acts
}
