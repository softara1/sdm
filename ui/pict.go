package ui

import (
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"munazzil/engine"
)

// Munazzil's own colorful pictograms, drawn from primitives in code. No
// borrowed artwork: every shape below is ours, only the general idea (a big
// illustrated icon per command, like classic download managers) is shared.
const (
	pkAddURL = iota
	pkResume
	pkStop
	pkStopAll
	pkDelete
	pkDelDone
	pkOptions
	pkSched
	pkStartQ
	pkStopQ
	pkGrabber
	pkFriend
	pkFolderY
	pkFolderOpen
	pkTreeAll
	pkTreeUnfin
	pkTreeFin
	pkTreeGrab
	pkTreeQueue
	pkCatArch
	pkCatDoc
	pkCatMusic
	pkCatProg
	pkCatVid
	pkFileVid
	pkFileAud
	pkFileArch
	pkFileDoc
	pkFileProg
	pkFileImg
	pkFileGen
)

var (
	pkBlue   = color.NRGBA{0x2E, 0x7D, 0xD6, 0xFF}
	pkSky    = color.NRGBA{0x5C, 0xB3, 0xEF, 0xFF}
	pkNavy   = color.NRGBA{0x1B, 0x4F, 0x8A, 0xFF}
	pkYellow = color.NRGBA{0xF7, 0xC8, 0x3C, 0xFF}
	pkOrange = color.NRGBA{0xE8, 0x9B, 0x2E, 0xFF}
	pkGreen  = color.NRGBA{0x37, 0xA9, 0x5C, 0xFF}
	pkRed    = color.NRGBA{0xD8, 0x43, 0x3B, 0xFF}
	pkPurple = color.NRGBA{0x8B, 0x5C, 0xC7, 0xFF}
	pkWhite  = color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF}
	pkPaper  = color.NRGBA{0xFB, 0xFC, 0xFE, 0xFF}
	pkGrey   = color.NRGBA{0x9A, 0xA5, 0xB1, 0xFF}
	pkDGrey  = color.NRGBA{0x5D, 0x68, 0x74, 0xFF}
	pkGold   = color.NRGBA{0xE3, 0xA9, 0x1E, 0xFF}
)

// pictCanvas collects filled shapes in unit-square coordinates.
type pictCanvas struct {
	gtx layout.Context
	f   float32
}

func (c pictCanvas) pt(x, y float32) f32.Point { return f32.Pt(c.f*x, c.f*y) }

func (c pictCanvas) poly(col color.NRGBA, pts ...float32) {
	var p clip.Path
	p.Begin(c.gtx.Ops)
	p.MoveTo(c.pt(pts[0], pts[1]))
	for i := 2; i+1 < len(pts); i += 2 {
		p.LineTo(c.pt(pts[i], pts[i+1]))
	}
	p.Close()
	paint.FillShape(c.gtx.Ops, col, clip.Stroke{Path: p.End(), Width: c.f * 0.015}.Op())
}

func (c pictCanvas) circ(col color.NRGBA, cx, cy, r float32) {
	var p clip.Path
	p.Begin(c.gtx.Ops)
	const n = 26
	for i := 0; i <= n; i++ {
		a := float64(i) * 6.283185307 / n
		x := cx + r*float32(cosf(a))
		y := cy + r*float32(sinf(a))
		if i == 0 {
			p.MoveTo(c.pt(x, y))
		} else {
			p.LineTo(c.pt(x, y))
		}
	}
	p.Close()
	paint.FillShape(c.gtx.Ops, col, clip.Stroke{Path: p.End(), Width: 1}.Op())
}

func (c pictCanvas) ring(col color.NRGBA, cx, cy, r, w float32) {
	var p clip.Path
	p.Begin(c.gtx.Ops)
	const n = 26
	for i := 0; i <= n; i++ {
		a := float64(i) * 6.283185307 / n
		x := cx + r*float32(cosf(a))
		y := cy + r*float32(sinf(a))
		if i == 0 {
			p.MoveTo(c.pt(x, y))
		} else {
			p.LineTo(c.pt(x, y))
		}
	}
	p.Close()
	paint.FillShape(c.gtx.Ops, col, clip.Stroke{Path: p.End(), Width: c.f * w}.Op())
}

func (c pictCanvas) rr(col color.NRGBA, x, y, w, h, r float32) {
	s := c.f
	rect := image.Rectangle{
		Min: image.Pt(int(x*s), int(y*s)),
		Max: image.Pt(int((x+w)*s), int((y+h)*s)),
	}
	paint.FillShape(c.gtx.Ops, col, clip.UniformRRect(rect, int(r*s)).Op(c.gtx.Ops))
}

func (c pictCanvas) rect(col color.NRGBA, x, y, w, h float32) { c.rr(col, x, y, w, h, 0) }

// folder draws the classic two-tone folder; open shows paper peeking out.
func (c pictCanvas) folder(open bool) {
	c.poly(pkGold, 0.06, 0.30, 0.06, 0.82, 0.94, 0.82, 0.94, 0.30)   // back
	c.rect(pkGold, 0.06, 0.22, 0.34, 0.12)                           // tab
	c.poly(pkYellow, 0.06, 0.38, 0.06, 0.86, 0.94, 0.86, 0.94, 0.38) // front
	if open {
		c.poly(pkWhite, 0.14, 0.42, 0.86, 0.42, 0.80, 0.60, 0.20, 0.60) // paper peeking
	}
}

// arrowDown is the download arrow used on several commands.
func (c pictCanvas) arrowDown(col color.NRGBA, cx, top, bot, w float32) {
	c.rect(col, cx-w/2, top, w, (bot-top)*0.62)
	hw := w * 2.2
	c.poly(col, cx-hw/2, top+(bot-top)*0.55, cx+hw/2, top+(bot-top)*0.55, cx, bot)
}

// playTri points right.
func (c pictCanvas) playTri(col color.NRGBA, cx, cy, r float32) {
	c.poly(col, cx-r*0.7, cy-r, cx-r*0.7, cy+r, cx+r, cy)
}

// drawPict paints pictogram k in a dpd-dp square, in full color.
func drawPict(gtx layout.Context, k int, dpd int) layout.Dimensions {
	s := gtx.Dp(unit.Dp(dpd))
	c := pictCanvas{gtx: gtx, f: float32(s)}
	switch k {
	case pkAddURL:
		c.rr(pkBlue, 0.08, 0.10, 0.84, 0.80, 0.16)
		c.rr(pkSky, 0.08, 0.10, 0.84, 0.30, 0.16)
		c.arrowDown(pkWhite, 0.5, 0.20, 0.66, 0.09)
		c.rect(pkWhite, 0.26, 0.72, 0.48, 0.06)
		c.circ(pkGreen, 0.78, 0.24, 0.15)
		c.rect(pkWhite, 0.755, 0.15, 0.05, 0.18)
		c.rect(pkWhite, 0.69, 0.215, 0.18, 0.05)
	case pkResume:
		c.rr(pkNavy, 0.12, 0.08, 0.66, 0.84, 0.10)
		c.rr(pkPaper, 0.15, 0.11, 0.60, 0.78, 0.08)
		c.rect(pkGrey, 0.22, 0.24, 0.46, 0.05)
		c.rect(pkGrey, 0.22, 0.36, 0.46, 0.05)
		c.circ(pkGreen, 0.66, 0.66, 0.26)
		c.playTri(pkWhite, 0.68, 0.66, 0.14)
	case pkStop:
		c.rr(pkNavy, 0.12, 0.08, 0.66, 0.84, 0.10)
		c.rr(pkPaper, 0.15, 0.11, 0.60, 0.78, 0.08)
		c.rect(pkGrey, 0.22, 0.24, 0.46, 0.05)
		c.rect(pkGrey, 0.22, 0.36, 0.46, 0.05)
		c.circ(pkRed, 0.66, 0.66, 0.26)
		c.rect(pkWhite, 0.58, 0.58, 0.16, 0.16)
	case pkStopAll:
		c.rr(pkDGrey, 0.08, 0.14, 0.60, 0.76, 0.10)
		c.rr(pkGrey, 0.11, 0.17, 0.54, 0.70, 0.08)
		c.rr(pkNavy, 0.22, 0.06, 0.60, 0.76, 0.10)
		c.rr(pkPaper, 0.25, 0.09, 0.54, 0.70, 0.08)
		c.circ(pkRed, 0.68, 0.68, 0.26)
		c.rect(pkWhite, 0.60, 0.60, 0.16, 0.16)
	case pkDelete:
		c.rr(pkDGrey, 0.21, 0.27, 0.58, 0.64, 0.12)
		c.rr(pkGrey, 0.24, 0.30, 0.52, 0.58, 0.10)
		c.rect(pkDGrey, 0.18, 0.22, 0.64, 0.09)
		c.rect(pkDGrey, 0.40, 0.12, 0.20, 0.08)
		c.rect(pkPaper, 0.36, 0.40, 0.06, 0.38)
		c.rect(pkPaper, 0.48, 0.40, 0.06, 0.38)
		c.rect(pkPaper, 0.60, 0.40, 0.06, 0.38)
	case pkDelDone:
		c.rr(pkPurple, 0.12, 0.20, 0.72, 0.62, 0.12)
		c.rr(color.NRGBA{0x6D, 0x42, 0xA8, 0xFF}, 0.12, 0.20, 0.72, 0.20, 0.12)
		c.circ(pkGreen, 0.68, 0.66, 0.24)
		c.poly(pkWhite, 0.58, 0.66, 0.65, 0.73, 0.78, 0.56, 0.74, 0.52, 0.65, 0.66, 0.61, 0.62)
	case pkOptions:
		c.circ(pkGrey, 0.42, 0.42, 0.30)
		c.circ(pkPaper, 0.42, 0.42, 0.13)
		for i := 0; i < 8; i++ {
			a := float64(i) * 0.785398
			dx, dy := float32(cosf(a)), float32(sinf(a))
			c.rr(pkGrey, 0.42+dx*0.30-0.045, 0.42+dy*0.30-0.045, 0.09, 0.09, 0.02)
		}
		c.circ(pkDGrey, 0.72, 0.72, 0.18)
		c.circ(pkPaper, 0.72, 0.72, 0.08)
	case pkSched:
		c.circ(pkOrange, 0.5, 0.54, 0.34)
		c.circ(pkPaper, 0.5, 0.54, 0.27)
		c.rect(pkNavy, 0.485, 0.36, 0.03, 0.20)
		c.poly(pkNavy, 0.5, 0.54, 0.63, 0.62, 0.61, 0.65, 0.49, 0.58)
		c.rect(pkDGrey, 0.30, 0.10, 0.08, 0.12)
		c.rect(pkDGrey, 0.62, 0.10, 0.08, 0.12)
		c.circ(pkRed, 0.5, 0.54, 0.035)
	case pkStartQ:
		c.folder(false)
		c.rr(pkGreen, 0.34, 0.10, 0.44, 0.20, 0.06)
		c.playTri(pkWhite, 0.44, 0.20, 0.075)
		c.rect(pkWhite, 0.53, 0.155, 0.20, 0.045)
		c.rect(pkWhite, 0.53, 0.215, 0.14, 0.045)
	case pkStopQ:
		c.folder(false)
		c.rr(pkRed, 0.34, 0.10, 0.44, 0.20, 0.06)
		c.rect(pkWhite, 0.42, 0.145, 0.05, 0.13)
		c.rect(pkWhite, 0.50, 0.145, 0.05, 0.13)
		c.rect(pkWhite, 0.60, 0.155, 0.14, 0.045)
		c.rect(pkWhite, 0.60, 0.215, 0.10, 0.045)
	case pkGrabber:
		c.circ(pkSky, 0.46, 0.48, 0.36)
		c.ring(pkNavy, 0.46, 0.48, 0.36, 0.03)
		c.rect(pkNavy, 0.12, 0.455, 0.68, 0.05)
		c.ring(pkNavy, 0.46, 0.48, 0.18, 0.025)
		c.circ(pkYellow, 0.76, 0.24, 0.16)
		c.arrowDown(pkNavy, 0.76, 0.155, 0.30, 0.045)
	case pkFriend:
		c.rr(pkYellow, 0.10, 0.26, 0.80, 0.52, 0.08)
		c.poly(pkGold, 0.10, 0.28, 0.50, 0.56, 0.90, 0.28)
		c.circ(pkRed, 0.72, 0.22, 0.13)
		c.poly(pkWhite, 0.72, 0.27, 0.66, 0.20, 0.69, 0.16, 0.72, 0.185, 0.75, 0.16, 0.78, 0.20)
	case pkFolderY:
		c.folder(false)
	case pkFolderOpen:
		c.folder(true)
	case pkTreeAll:
		c.folder(false)
		c.circ(pkSky, 0.70, 0.34, 0.17)
		c.rect(pkNavy, 0.585, 0.325, 0.23, 0.03)
	case pkTreeUnfin:
		c.folder(false)
		c.circ(pkBlue, 0.70, 0.34, 0.17)
		c.rect(pkWhite, 0.665, 0.27, 0.07, 0.14)
	case pkTreeFin:
		c.folder(false)
		c.circ(pkGreen, 0.70, 0.34, 0.17)
		c.poly(pkWhite, 0.63, 0.34, 0.68, 0.39, 0.78, 0.28, 0.75, 0.25, 0.68, 0.33, 0.65, 0.31)
	case pkTreeGrab:
		c.folder(false)
		c.circ(pkSky, 0.70, 0.34, 0.17)
		c.arrowDown(pkNavy, 0.70, 0.26, 0.42, 0.04)
	case pkTreeQueue:
		c.folder(false)
		c.circ(pkOrange, 0.70, 0.34, 0.17)
		c.rect(pkWhite, 0.685, 0.28, 0.03, 0.08)
		c.rect(pkWhite, 0.685, 0.345, 0.075, 0.03)
	case pkCatArch:
		c.rr(pkBlue, 0.16, 0.14, 0.68, 0.72, 0.10)
		c.rect(pkNavy, 0.16, 0.34, 0.68, 0.05)
		c.rect(pkNavy, 0.16, 0.58, 0.68, 0.05)
		c.circ(pkYellow, 0.5, 0.235, 0.06)
	case pkCatDoc:
		c.rr(pkNavy, 0.20, 0.10, 0.60, 0.80, 0.08)
		c.rr(pkPaper, 0.23, 0.13, 0.54, 0.74, 0.06)
		c.poly(pkSky, 0.62, 0.12, 0.78, 0.28, 0.62, 0.28)
		c.rect(pkGrey, 0.30, 0.40, 0.40, 0.045)
		c.rect(pkGrey, 0.30, 0.52, 0.40, 0.045)
		c.rect(pkGrey, 0.30, 0.64, 0.28, 0.045)
	case pkCatMusic:
		c.circ(pkPurple, 0.34, 0.68, 0.16)
		c.rect(pkPurple, 0.46, 0.18, 0.06, 0.52)
		c.poly(pkPurple, 0.46, 0.18, 0.80, 0.26, 0.80, 0.36, 0.46, 0.28)
	case pkCatProg:
		c.rr(pkNavy, 0.14, 0.18, 0.72, 0.56, 0.08)
		c.rect(pkSky, 0.14, 0.18, 0.72, 0.14)
		c.circ(pkRed, 0.21, 0.25, 0.028)
		c.circ(pkYellow, 0.29, 0.25, 0.028)
		c.circ(pkGreen, 0.37, 0.25, 0.028)
		c.rect(pkWhite, 0.22, 0.42, 0.30, 0.05)
		c.rect(pkWhite, 0.22, 0.54, 0.44, 0.05)
	case pkCatVid:
		c.rr(pkDGrey, 0.10, 0.22, 0.80, 0.56, 0.10)
		for i := 0; i < 4; i++ {
			x := 0.16 + float32(i)*0.19
			c.rect(pkPaper, x, 0.26, 0.10, 0.08)
			c.rect(pkPaper, x, 0.66, 0.10, 0.08)
		}
		c.playTri(pkYellow, 0.5, 0.5, 0.14)
	case pkFileVid:
		c.rr(pkDGrey, 0.08, 0.20, 0.84, 0.60, 0.10)
		c.playTri(pkYellow, 0.5, 0.5, 0.16)
	case pkFileAud:
		c.circ(pkPurple, 0.36, 0.66, 0.17)
		c.rect(pkPurple, 0.49, 0.16, 0.07, 0.52)
		c.poly(pkPurple, 0.49, 0.16, 0.82, 0.24, 0.82, 0.34, 0.49, 0.26)
	case pkFileArch:
		c.rr(pkBlue, 0.14, 0.12, 0.72, 0.76, 0.10)
		c.rect(pkNavy, 0.14, 0.34, 0.72, 0.05)
		c.rect(pkNavy, 0.14, 0.60, 0.72, 0.05)
		c.circ(pkYellow, 0.5, 0.23, 0.07)
	case pkFileDoc:
		c.rr(pkNavy, 0.18, 0.08, 0.64, 0.84, 0.08)
		c.rr(pkPaper, 0.21, 0.11, 0.58, 0.78, 0.06)
		c.poly(pkSky, 0.64, 0.10, 0.80, 0.26, 0.64, 0.26)
		c.rect(pkGrey, 0.28, 0.40, 0.44, 0.05)
		c.rect(pkGrey, 0.28, 0.52, 0.44, 0.05)
		c.rect(pkGrey, 0.28, 0.64, 0.30, 0.05)
	case pkFileProg:
		c.rr(pkNavy, 0.12, 0.16, 0.76, 0.60, 0.08)
		c.rect(pkSky, 0.12, 0.16, 0.76, 0.15)
		c.rect(pkWhite, 0.20, 0.44, 0.32, 0.05)
		c.rect(pkWhite, 0.20, 0.56, 0.48, 0.05)
	case pkFileImg:
		c.rr(pkSky, 0.10, 0.18, 0.80, 0.64, 0.08)
		c.circ(pkYellow, 0.32, 0.36, 0.09)
		c.poly(pkGreen, 0.10, 0.82, 0.40, 0.50, 0.58, 0.68, 0.72, 0.56, 0.90, 0.70, 0.90, 0.82)
	default: // pkFileGen
		c.rr(pkPaper, 0.20, 0.10, 0.60, 0.80, 0.06)
		c.poly(pkGrey, 0.64, 0.10, 0.80, 0.26, 0.64, 0.26)
	}
	return layout.Dimensions{Size: image.Pt(s, s)}
}

// filePict picks the file-type pictogram for a download name.
func filePict(name string) int {
	switch engine.Categorize(name) {
	case engine.CatVideo:
		return pkFileVid
	case engine.CatMusic:
		return pkFileAud
	case engine.CatArchives:
		return pkFileArch
	case engine.CatDocuments:
		return pkFileDoc
	case engine.CatPrograms:
		return pkFileProg
	}
	return pkFileGen
}
