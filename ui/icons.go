package ui

import (
	"image"
	"image/color"
	"math"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// Munazzil's own icon set, drawn as vector strokes (no borrowed artwork).
// Every toolbar command and every category gets one, so the bar reads at a
// glance like a download manager should.
const (
	icAdd = iota
	icResume
	icPause
	icFolder
	icRedl
	icLink
	icTrash
	icGear
	icAll
	icDone
	icPending
	icArchive
	icDoc
	icMusic
	icProgram
	icVideo
	icOther
)

var catIcons = map[string]int{
	"": icAll, "done": icDone, "pending": icPending, "archives": icArchive,
	"documents": icDoc, "music": icMusic, "programs": icProgram, "video": icVideo, "other": icOther,
}

// drawIcon paints icon k in a square of dpd dp.
func drawIcon(gtx layout.Context, k int, dpd int, col color.NRGBA) layout.Dimensions {
	s := gtx.Dp(unit.Dp(dpd))
	f := float32(s)
	pt := func(x, y float32) f32.Point { return f32.Pt(f*x, f*y) }
	var p clip.Path
	p.Begin(gtx.Ops)
	line := func(x1, y1, x2, y2 float32) { p.MoveTo(pt(x1, y1)); p.LineTo(pt(x2, y2)) }
	poly := func(pts ...float32) {
		p.MoveTo(pt(pts[0], pts[1]))
		for i := 2; i+1 < len(pts); i += 2 {
			p.LineTo(pt(pts[i], pts[i+1]))
		}
		p.Close()
	}
	circ := func(cx, cy, r float32) {
		const n = 20
		for i := 0; i <= n; i++ {
			a := float64(i) * 6.283185307 / n
			x := cx + r*float32(cosf(a))
			y := cy + r*float32(sinf(a))
			if i == 0 {
				p.MoveTo(pt(x, y))
			} else {
				p.LineTo(pt(x, y))
			}
		}
	}
	filled := false
	switch k {
	case icAdd:
		circ(0.5, 0.5, 0.4)
		line(0.5, 0.3, 0.5, 0.7)
		line(0.3, 0.5, 0.7, 0.5)
	case icResume:
		circ(0.5, 0.5, 0.4)
		poly(0.42, 0.34, 0.68, 0.5, 0.42, 0.66)
	case icPause:
		circ(0.5, 0.5, 0.4)
		line(0.4, 0.34, 0.4, 0.66)
		line(0.6, 0.34, 0.6, 0.66)
	case icFolder:
		poly(0.1, 0.25, 0.4, 0.25, 0.48, 0.34, 0.9, 0.34, 0.9, 0.78, 0.1, 0.78)
	case icRedl:
		for i := 0; i <= 16; i++ {
			a := 0.6 + float64(i)*(5.2/16)
			x, y := 0.5+0.32*float32(cosf(a)), 0.5+0.32*float32(sinf(a))
			if i == 0 {
				p.MoveTo(pt(x, y))
			} else {
				p.LineTo(pt(x, y))
			}
		}
		poly(0.84, 0.18, 0.84, 0.46, 0.58, 0.46)
	case icLink:
		poly(0.12, 0.4, 0.42, 0.4, 0.42, 0.6, 0.12, 0.6)
		poly(0.58, 0.4, 0.88, 0.4, 0.88, 0.6, 0.58, 0.6)
		line(0.42, 0.5, 0.58, 0.5)
		line(0.5, 0.15, 0.5, 0.3)
		line(0.5, 0.7, 0.5, 0.85)
	case icTrash:
		line(0.18, 0.28, 0.82, 0.28)
		line(0.4, 0.28, 0.4, 0.16)
		line(0.4, 0.16, 0.6, 0.16)
		line(0.6, 0.16, 0.6, 0.28)
		poly(0.26, 0.28, 0.74, 0.28, 0.68, 0.86, 0.32, 0.86)
		line(0.5, 0.42, 0.5, 0.72)
	case icGear:
		circ(0.5, 0.5, 0.16)
		circ(0.5, 0.5, 0.32)
		for i := 0; i < 8; i++ {
			a := float64(i) * 0.785398
			c, s := float32(cosf(a)), float32(sinf(a))
			line(0.5+0.32*c, 0.5+0.32*s, 0.5+0.42*c, 0.5+0.42*s)
		}
	case icAll:
		line(0.5, 0.12, 0.5, 0.62)
		line(0.28, 0.42, 0.5, 0.64)
		line(0.5, 0.64, 0.72, 0.42)
		line(0.16, 0.84, 0.84, 0.84)
	case icDone:
		circ(0.5, 0.5, 0.4)
		line(0.3, 0.52, 0.45, 0.67)
		line(0.45, 0.67, 0.72, 0.36)
	case icPending:
		circ(0.5, 0.5, 0.4)
		line(0.5, 0.26, 0.5, 0.5)
		line(0.5, 0.5, 0.66, 0.6)
	case icArchive:
		poly(0.18, 0.12, 0.82, 0.12, 0.82, 0.88, 0.18, 0.88)
		line(0.5, 0.12, 0.5, 0.5)
		line(0.42, 0.22, 0.58, 0.22)
		line(0.42, 0.34, 0.58, 0.34)
		poly(0.42, 0.5, 0.58, 0.5, 0.58, 0.66, 0.42, 0.66)
	case icDoc:
		poly(0.24, 0.1, 0.62, 0.1, 0.8, 0.28, 0.8, 0.9, 0.24, 0.9)
		line(0.62, 0.1, 0.62, 0.28)
		line(0.62, 0.28, 0.8, 0.28)
		line(0.34, 0.5, 0.7, 0.5)
		line(0.34, 0.66, 0.7, 0.66)
	case icMusic:
		line(0.4, 0.2, 0.4, 0.72)
		line(0.4, 0.2, 0.78, 0.12)
		line(0.78, 0.12, 0.78, 0.62)
		circ(0.3, 0.74, 0.11)
		circ(0.68, 0.64, 0.11)
	case icProgram:
		poly(0.1, 0.18, 0.9, 0.18, 0.9, 0.82, 0.1, 0.82)
		line(0.1, 0.34, 0.9, 0.34)
		line(0.22, 0.26, 0.26, 0.26)
		line(0.34, 0.26, 0.38, 0.26)
	case icVideo:
		poly(0.1, 0.22, 0.9, 0.22, 0.9, 0.78, 0.1, 0.78)
		poly(0.42, 0.38, 0.62, 0.5, 0.42, 0.62)
	default:
		circ(0.25, 0.5, 0.06)
		circ(0.5, 0.5, 0.06)
		circ(0.75, 0.5, 0.06)
	}
	_ = filled
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: p.End(), Width: f * 0.075}.Op())
	return layout.Dimensions{Size: image.Pt(s, s)}
}

// toolBtn is a toolbar command: icon over a short label, a soft tile on
// hover. primary uses the accent colour (Add new link).
func (u *UI) toolBtn(b *widget.Clickable, ic int, label string, primary bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return material.Clickable(gtx, b, func(gtx layout.Context) layout.Dimensions {
			bg := color.NRGBA{}
			fg := u.pal.text
			if primary {
				fg = u.pal.accent
			}
			if b.Hovered() || b.Pressed() {
				bg = u.pal.cardHi
				fg = u.pal.accent
			}
			gtx.Constraints.Min = image.Point{}
			gtx.Constraints.Max.Y = gtx.Dp(unit.Dp(64))
			mac := op.Record(gtx.Ops)
			dims := layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(3), Left: unit.Dp(8), Right: unit.Dp(8)}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return drawIcon(gtx, ic, 26, fg) }),
						layout.Rigid(layout.Spacer{Height: unit.Dp(2)}.Layout),
						layout.Rigid(u.lbl(11, fg, label, 1, 1)),
					)
				})
			call := mac.Stop()
			if bg.A != 0 {
				paint.FillShape(gtx.Ops, bg, clip.UniformRRect(image.Rectangle{Max: dims.Size}, gtx.Dp(unit.Dp(6))).Op(gtx.Ops))
			}
			call.Add(gtx.Ops)
			return dims
		})
	}
}

func cosf(a float64) float64 { return math.Cos(a) }
func sinf(a float64) float64 { return math.Sin(a) }
