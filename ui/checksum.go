package ui

import (
	"context"
	"fmt"
	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"image"
	"image/color"
	"io"
	"munazzil/engine"
	"strings"
)

type checksumResult struct {
	sum string
	err error
}
type checksumProgress struct{ done, total int64 }
type checksumUI struct {
	open             bool
	id, name         string
	busy             bool
	sum, err         string
	done, total      int64
	cancel           context.CancelFunc
	result           chan checksumResult
	progress         chan checksumProgress
	expected         widget.Editor
	run, close, copy widget.Clickable
}

func (u *UI) openChecksum() {
	in := u.selectedInfo()
	if u.checksum.cancel != nil {
		u.checksum.cancel()
	}
	u.checksum = checksumUI{open: true}
	u.checksum.expected.SingleLine = true
	if in == nil || in.Status != engine.StatusDone {
		u.checksum.err = u.checkText("اختر ملفاً مكتملاً أولاً.", "Select a completed file first.")
		return
	}
	u.checksum.id, u.checksum.name = in.ID, in.Filename
}
func (u *UI) checkText(ar, en string) string {
	if u.Lang == "en" {
		return en
	}
	return ar
}
func (u *UI) startChecksum() {
	c := &u.checksum
	if c.busy || c.id == "" || u.mgr == nil {
		return
	}
	c.busy = true
	c.sum = ""
	c.err = ""
	c.done = 0
	c.total = 0
	ctx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel
	results := make(chan checksumResult, 1)
	progress := make(chan checksumProgress, 1)
	c.result, c.progress = results, progress
	id := c.id
	mgr := u.mgr
	invalidate := u.inv
	go func() {
		sum, e := mgr.HashCompleted(ctx, id, func(done, total int64) {
			select {
			case progress <- checksumProgress{done, total}:
			default:
			}
			if invalidate != nil {
				invalidate()
			}
		})
		results <- checksumResult{sum, e}
		if invalidate != nil {
			invalidate()
		}
	}()
}
func (u *UI) closeChecksum() {
	if u.checksum.cancel != nil {
		u.checksum.cancel()
	}
	u.checksum.open = false
}
func (u *UI) checksumDialog() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		c := &u.checksum
		select {
		case p := <-c.progress:
			c.done, c.total = p.done, p.total
		default:
		}
		select {
		case r := <-c.result:
			c.busy = false
			c.sum = r.sum
			if r.err != nil {
				c.err = u.checkText("تعذّر التحقق: الملف غير مكتمل أو مفقود أو تغيّر أثناء القراءة. أعد المحاولة.", "Cannot verify: the file is incomplete, missing, or changed while reading. Try again.")
			}
		default:
		}
		if c.close.Clicked(gtx) {
			u.closeChecksum()
			return layout.Dimensions{}
		}
		if c.run.Clicked(gtx) {
			u.startChecksum()
		}
		if c.copy.Clicked(gtx) && c.sum != "" {
			gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(c.sum))})
		}
		return layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				defer clip.Rect(image.Rectangle{Max: gtx.Constraints.Max}).Push(gtx.Ops).Pop()
				paint.Fill(gtx.Ops, color.NRGBA{A: 120})
				return layout.Dimensions{Size: gtx.Constraints.Max}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = gtx.Constraints.Max
				return u.movableCenter(gtx, "checksum", func(gtx layout.Context) layout.Dimensions {
					width := min(gtx.Constraints.Max.X-gtx.Dp(32), gtx.Dp(620))
					gtx.Constraints.Min.X, gtx.Constraints.Max.X = width, width
					return fillRounded(gtx, 10, u.pal.card, func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							full := func(w layout.Widget) layout.Widget {
								return func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min.X = gtx.Constraints.Max.X
									return w(gtx)
								}
							}
							sum := c.sum
							if len(sum) == 64 {
								sum = sum[:32] + "\n" + sum[32:]
							}
							status := c.err
							col := u.pal.red
							if c.busy {
								status = u.checkText("جارٍ حساب البصمة محلياً...", "Calculating locally...") + fmt.Sprintf(" %s / %s", humanBytes(c.done), humanBytes(c.total))
								col = u.pal.muted
							}
							if c.sum != "" {
								status = u.checkText("الصق بصمة المصدر للمقارنة (اختياري).", "Paste the source checksum to compare (optional).")
								col = u.pal.muted
								if strings.TrimSpace(c.expected.Text()) != "" {
									expected, e := engine.NormalizeSHA256(c.expected.Text())
									switch {
									case e != nil:
										status = u.checkText("يلزم 64 محرفاً بالنظام الست عشري فقط.", "Enter exactly 64 hexadecimal characters.")
										col = u.pal.red
									case expected == c.sum:
										status = u.checkText("البصمتان متطابقتان.", "Checksums match.")
										col = u.pal.green
									default:
										status = u.checkText("البصمتان غير متطابقتين. لا تعتمد الملف.", "Checksums do not match. Do not trust this file.")
										col = u.pal.red
									}
								}
							}
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(full(u.lbl(18, u.pal.text, u.checkText("التحقق من SHA-256", "Verify SHA-256"), u.align(), 1))),
								layout.Rigid(full(u.lbl(12, u.pal.muted, c.name, u.align(), 2))),
								layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
								layout.Rigid(full(u.lbl(12, u.pal.text, sum, text.Start, 2))),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									if c.sum == "" {
										return layout.Dimensions{}
									}
									gtx.Constraints.Min.X = gtx.Constraints.Max.X
									return layout.UniformInset(unit.Dp(6)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										e := material.Editor(u.Th, &c.expected, u.checkText("بصمة المصدر المتوقعة", "Expected source checksum"))
										e.TextSize = unit.Sp(12)
										e.Color = u.pal.text
										e.HintColor = u.pal.muted
										return e.Layout(gtx)
									})
								}),
								layout.Rigid(full(u.lbl(12, col, status, u.align(), 3))),
								layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
								layout.Rigid(full(u.lbl(11, u.pal.muted, u.checkText("لا يُرفع الملف ولا يُشغّل. تطابق البصمة لا يعني أن الملف آمن، ويعتمد على موثوقية المصدر.", "The file is not uploaded or executed. A matching checksum is not a safety verdict and depends on a trusted source."), u.align(), 3))),
								layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
										layout.Rigid(u.smallBtn(&c.close, u.checkText("إغلاق / إلغاء", "Close / cancel"), u.pal.cardHi, u.pal.text)),
										layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											if c.sum == "" {
												return layout.Dimensions{}
											}
											return u.smallBtn(&c.copy, u.checkText("نسخ البصمة", "Copy checksum"), u.pal.cardHi, u.pal.text)(gtx)
										}),
										layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											if c.busy || c.id == "" {
												return layout.Dimensions{}
											}
											return u.smallBtn(&c.run, u.checkText("حساب", "Calculate"), u.pal.accent, u.pal.onAccent)(gtx)
										}),
									)
								}),
							)
						})
					})
				})
			}),
		)
	}
}

// Explicitly separate from the pre-download info dialog: only a selected,
// completed local file may be verified.
