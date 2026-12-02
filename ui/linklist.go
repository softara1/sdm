package ui

import (
	"fmt"
	"gioui.org/io/clipboard"
	"gioui.org/io/key"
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
	"os"
	"path/filepath"
	"strings"
)

type linkFileResult struct {
	text             string
	saved, cancelled bool
	err              error
}
type linkListUI struct {
	open, export, busy        bool
	editor                    widget.Editor
	close, review, copy, file widget.Clickable
	summary, message          string
	bad                       bool
	result                    chan linkFileResult
}

func (u *UI) openLinkList(export bool) {
	u.links = linkListUI{open: true, export: export}
	u.links.editor.MaxLen = engine.MaxLinkListBytes + 1
	u.links.editor.ReadOnly = export
	if export {
		var snap []engine.Info
		if u.mgr != nil {
			snap = u.mgr.Snapshot()
		}
		out := engine.ExportLinkList(snap)
		if out.Included > 0 {
			u.links.editor.SetText(out.Text)
		}
		u.links.summary = fmt.Sprintf(u.checkText("روابط قابلة للتصدير: %d · مستبعدة: %d", "Exportable links: %d · omitted: %d"), out.Included, out.Omitted)
	}
}
func (u *UI) reviewLinkList() bool {
	links, e := engine.ParseLinkList(strings.NewReader(u.links.editor.Text()))
	if e != nil {
		u.links.message = u.checkText("لم تُقبل القائمة: ", "List rejected: ") + e.Error()
		u.links.bad = true
		return false
	}
	u.batchEd.SetText(strings.Join(links, "\n"))
	if u.mgr != nil {
		u.batchDir.SetText(u.mgr.DownloadDir())
	}
	u.batchImported = true
	u.batchOpen = true
	u.links.open = false
	return true
}

func readLinkListFile(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return "", e
	}
	if !st.Mode().IsRegular() {
		return "", fmt.Errorf("not a regular text file")
	}
	links, e := engine.ParseLinkList(f)
	if e != nil {
		return "", e
	}
	return strings.Join(links, "\n"), nil
}
func saveLinkListFile(path, text string) error {
	// The native Save dialog confirms replacement. Write a complete temporary
	// file in the same directory first, so a failed write keeps the old file.
	f, e := os.CreateTemp(filepath.Dir(path), ".munazzil-links-*.tmp")
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, e = f.WriteString(text); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(tmp, path)
}
func (u *UI) startLinkListFile() {
	c := &u.links
	if c.busy || (c.export && c.editor.Text() == "") {
		return
	}
	c.busy = true
	c.message = ""
	c.bad = false
	result := make(chan linkFileResult, 1)
	c.result = result
	export, text, inv := c.export, c.editor.Text(), u.inv
	go func() {
		path, e := pickLinkList(export)
		r := linkFileResult{cancelled: path == "" && e == nil, err: e}
		if e == nil && path != "" {
			if export {
				r.err = saveLinkListFile(path, text)
				r.saved = r.err == nil
			} else {
				r.text, r.err = readLinkListFile(path)
			}
		}
		result <- r
		if inv != nil {
			inv()
		}
	}()
}
func (u *UI) linkListDialog() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		c := &u.links
		select {
		case r := <-c.result:
			c.busy = false
			switch {
			case r.err != nil:
				c.message = u.checkText("تعذّر فتح أو حفظ القائمة. تحقق من الصيغة والحجم والصلاحية.", "Could not open or save the list. Check format, size and permissions.")
				c.bad = true
			case r.cancelled:
				c.message = ""
			case r.saved:
				c.message = u.checkText("حُفظت قائمة الروابط النصية.", "Text link list saved.")
			default:
				c.editor.SetText(r.text)
				c.message = u.checkText("حُمّلت القائمة محلياً. راجع الروابط قبل المتابعة.", "List loaded locally. Review the links before continuing.")
			}
		default:
		}
		if c.close.Clicked(gtx) {
			c.open = false
			return layout.Dimensions{}
		}
		if c.review.Clicked(gtx) && !c.export && !c.busy {
			u.reviewLinkList()
		}
		if c.copy.Clicked(gtx) && c.export && c.editor.Text() != "" {
			gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(c.editor.Text()))})
			c.message = u.checkText("نُسخت القائمة. راجعها قبل مشاركتها.", "List copied. Review it before sharing.")
		}
		if c.file.Clicked(gtx) {
			u.startLinkListFile()
		}
		title := u.checkText("استيراد قائمة روابط", "Import link list")
		hint := u.checkText("رابط HTTP/HTTPS واحد في كل سطر", "One HTTP/HTTPS URL per line")
		note := u.checkText("نص UTF-8 فقط، حتى 1 MiB و1000 رابط. لا اتصال أو تنزيل في هذه المعاينة. لا بيانات دخول ضمن الرابط.", "UTF-8 text only, up to 1 MiB and 1000 links. No network or downloads in this preview. No URL credentials.")
		if c.export {
			title = u.checkText("تصدير قائمة روابط", "Export link list")
			note = u.checkText("قد يحتوي مسار الرابط على معلومات خاصة. استُبعدت الروابط ذات الاستعلامات والأجزاء وبيانات الدخول، دون تعديلها. لا مسارات محلية أو إعدادات أو تقدم تنزيل.", "URL paths may contain private information. URLs with queries, fragments or credentials were omitted, not modified. No local paths, settings or download progress.")
		}
		return layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				defer clip.Rect(image.Rectangle{Max: gtx.Constraints.Max}).Push(gtx.Ops).Pop()
				paint.Fill(gtx.Ops, color.NRGBA{A: 120})
				return layout.Dimensions{Size: gtx.Constraints.Max}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = gtx.Constraints.Max
				return u.movableCenter(gtx, "linklist", func(gtx layout.Context) layout.Dimensions {
					w := min(gtx.Constraints.Max.X-gtx.Dp(32), gtx.Dp(650))
					gtx.Constraints.Min.X = w
					gtx.Constraints.Max.X = w
					return fillRounded(gtx, 10, u.pal.card, func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							full := func(w layout.Widget) layout.Widget {
								return func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min.X = gtx.Constraints.Max.X
									return w(gtx)
								}
							}
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(full(u.lbl(18, u.pal.text, title, u.align(), 1))),
								layout.Rigid(full(u.lbl(11, u.pal.muted, note, u.align(), 4))),
								layout.Rigid(full(u.lbl(12, u.pal.text, c.summary, u.align(), 1))),
								layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return fillRounded(gtx, 6, u.pal.bg, func(gtx layout.Context) layout.Dimensions {
										return layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
											gtx.Constraints.Min.X = gtx.Constraints.Max.X
											h := min(gtx.Dp(170), gtx.Constraints.Max.Y)
											gtx.Constraints.Min.Y = h
											gtx.Constraints.Max.Y = h
											e := material.Editor(u.Th, &c.editor, hint)
											e.Color = u.pal.text
											e.HintColor = u.pal.muted
											e.TextSize = unit.Sp(12)
											return e.Layout(gtx)
										})
									})
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									col := u.pal.green
									if c.bad {
										col = u.pal.red
									}
									return full(u.lbl(11, col, c.message, text.Start, 3))(gtx)
								}),
								layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									kids := []layout.FlexChild{layout.Rigid(u.smallBtn(&c.close, u.t("cancel"), u.pal.cardHi, u.pal.text))}
									if !c.busy {
										fileLabel := u.checkText("فتح ملف نصي", "Open text file")
										actLabel := u.checkText("مراجعة للإضافة", "Review to add")
										act := &c.review
										if c.export {
											fileLabel = u.checkText("حفظ ملف نصي", "Save text file")
											actLabel = u.checkText("نسخ القائمة", "Copy list")
											act = &c.copy
										}
										kids = append(kids, layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout), layout.Rigid(u.smallBtn(&c.file, fileLabel, u.pal.cardHi, u.pal.text)), layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout), layout.Rigid(u.smallBtn(act, actLabel, u.pal.accent, u.pal.onAccent)))
									}
									return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
								}),
							)
						})
					})
				})
			}))
	}
}

// focusLinkList is separate so input reaches the actual editor after opening.
func (u *UI) focusLinkList(gtx layout.Context) { gtx.Execute(key.FocusCmd{Tag: &u.links.editor}) }
