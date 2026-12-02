package ui

import (
	"fmt"
	"image"
	"image/color"

	"gioui.org/f32"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"munazzil/engine"
)

// treeRow is one node of the category tree.
type treeRow struct {
	id    string // catFilter value; nodes without a filter use a unique key
	key   string
	label string // literal label when set (queue names)
	icon  int
	depth int
	count int
}

// sidebar is the category tree (الفئات): nested branches with folder icons,
// expand/collapse boxes and per-node counts, like the classic managers.
func (u *UI) sidebar(rtl bool, snap []engine.Info) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		// The category panel stretches from toolbar to status bar.
		gtx.Constraints.Min.Y = gtx.Constraints.Max.Y
		if u.catBtns == nil {
			u.catBtns = map[string]*widget.Clickable{}
		}
		if u.treeOpen == nil {
			u.treeOpen = map[string]bool{"catAll": true, "catQueues": true}
		}
		if u.treeTogs == nil {
			u.treeTogs = map[string]*widget.Clickable{}
		}
		counts := map[string]int{}
		for _, in := range snap {
			counts[""]++
			if in.Status == engine.StatusDone {
				counts["done"]++
			} else {
				counts["pending"]++
			}
			counts[string(engine.Categorize(in.Filename))]++
		}
		queued := 0
		for _, q := range u.allQueues() {
			queued += q.Count
		}
		if u.closeCats.Clicked(gtx) {
			u.catsHidden = true
		}

		rows := []treeRow{{id: "", key: "catAll", icon: pkTreeAll, count: counts[""]}}
		if u.treeOpen["catAll"] {
			for _, d := range []struct{ id, key string }{
				{"archives", "cat_archives"},
				{"documents", "cat_documents"},
				{"music", "cat_music"},
				{"programs", "cat_programs"},
				{"video", "cat_video"},
				{"other", "cat_other"},
			} {
				ic := pkFileGen
				switch d.id {
				case "archives":
					ic = pkCatArch
				case "documents":
					ic = pkCatDoc
				case "music":
					ic = pkCatMusic
				case "programs":
					ic = pkCatProg
				case "video":
					ic = pkCatVid
				}
				rows = append(rows, treeRow{id: d.id, key: d.key, icon: ic, depth: 1, count: counts[d.id]})
			}
		}
		rows = append(rows,
			treeRow{id: "pending", key: "catPending", icon: pkTreeUnfin, count: counts["pending"]},
			treeRow{id: "done", key: "catDone", icon: pkTreeFin, count: counts["done"]},
			treeRow{id: "grabber", key: "catGrabber", icon: pkTreeGrab, count: 0},
			treeRow{id: "queues", key: "catQueues", icon: pkTreeQueue, count: queued},
		)
		queueKids := []engine.QueueInfo{}
		if u.treeOpen["catQueues"] {
			queueKids = u.allQueues()
		}

		items := []layout.FlexChild{
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(6), Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(gtx,
					func(gtx layout.Context) layout.Dimensions {
						lbl := layout.Rigid(u.lbl(11, u.pal.muted, u.t("categories"), u.align(), 1))
						gap := layout.Flexed(1, layout.Spacer{}.Layout)
						x := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return material.Clickable(gtx, &u.closeCats, func(gtx layout.Context) layout.Dimensions {
								return layout.UniformInset(unit.Dp(6)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return xIcon(gtx, 14, u.pal.text)
								})
							})
						})
						kids := []layout.FlexChild{lbl, gap, x}
						if rtl {
							kids = reversed(kids)
						}
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
					})
			}),
		}

		rowWidget := func(r treeRow, expandable, expanded bool) layout.FlexChild {
			btn := u.catBtns[r.id+"|"+r.key]
			if btn == nil {
				btn = &widget.Clickable{}
				u.catBtns[r.id+"|"+r.key] = btn
			}
			if btn.Clicked(gtx) {
				switch r.id {
				case "grabber":
					u.batchOpen = true
				case "queues":
					// The queues branch expands; its children are informational.
				default:
					u.catFilter = r.id
				}
			}
			var tog *widget.Clickable
			if expandable {
				tog = u.treeTogs[r.key]
				if tog == nil {
					tog = &widget.Clickable{}
					u.treeTogs[r.key] = tog
				}
				if tog.Clicked(gtx) {
					u.treeOpen[r.key] = !u.treeOpen[r.key]
				}
			}
			return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				selected := u.catFilter == r.id && r.id != "queues" && r.id != "grabber"
				return material.Clickable(gtx, btn, func(gtx layout.Context) layout.Dimensions {
					bg := color.NRGBA{}
					if selected {
						bg = u.pal.cardHi
					}
					return fillRounded(gtx, 6, bg, func(gtx layout.Context) layout.Dimensions {
						ind := unit.Dp(8 + 18*r.depth)
						in := layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(2), Left: ind, Right: unit.Dp(8)}
						if rtl {
							in = layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(2), Left: unit.Dp(8), Right: ind}
						}
						return in.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							lc := u.pal.text
							if selected {
								lc = u.pal.accent
							}
							kids := []layout.FlexChild{}
							if expandable {
								kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return material.Clickable(gtx, tog, func(gtx layout.Context) layout.Dimensions {
										return layout.Inset{Right: unit.Dp(4), Left: unit.Dp(2)}.Layout(gtx,
											func(gtx layout.Context) layout.Dimensions { return u.expander(gtx, expanded) })
									})
								}))
							} else if r.depth == 0 {
								kids = append(kids, layout.Rigid(layout.Spacer{Width: unit.Dp(18)}.Layout))
							}
							kids = append(kids,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions { return drawPict(gtx, r.icon, 17) }),
								layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									label := r.label
									if label == "" {
										label = u.t(r.key)
									}
									return u.lbl(12, lc, label, u.align(), 1)(gtx)
								}),
								layout.Flexed(1, layout.Spacer{}.Layout),
								layout.Rigid(u.lbl(10, u.pal.muted, fmt.Sprintf("%d", r.count), text.End, 1)),
							)
							if rtl {
								kids = reversed(kids)
							}
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
						})
					})
				})
			})
		}

		for _, r := range rows {
			exp := (r.id == "" || r.key == "catQueues")
			items = append(items, rowWidget(r, exp, u.treeOpen[r.key]))
		}
		for _, q := range queueKids {
			items = append(items, rowWidget(treeRow{id: "queues", key: "q:" + q.ID, label: q.Name, icon: pkFolderY, depth: 1, count: q.Count}, false, false))
		}

		gtx.Constraints.Min.X = gtx.Dp(168)
		gtx.Constraints.Max.X = gtx.Dp(210)
		return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(6), Left: unit.Dp(10), Right: unit.Dp(4)}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				return boxed(gtx, 6, u.pal.card, u.pal.sep, fillH(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(2), Left: unit.Dp(4), Right: unit.Dp(4)}.Layout(gtx,
						func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx, items...)
						})
				}))
			})
	}
}

// expander draws the little bordered +/− box of a tree branch.
func (u *UI) expander(gtx layout.Context, open bool) layout.Dimensions {
	s := gtx.Dp(unit.Dp(12))
	rr := clip.UniformRRect(image.Rectangle{Max: image.Pt(s, s)}, gtx.Dp(2))
	st := rr.Push(gtx.Ops)
	paint.Fill(gtx.Ops, u.pal.card)
	paint.FillShape(gtx.Ops, u.pal.muted, clip.Stroke{Path: rr.Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())
	st.Pop()
	bar := func(x1, y1, x2, y2 float32) {
		w := float32(gtx.Dp(unit.Dp(1.5)))
		var p clip.Path
		p.Begin(gtx.Ops)
		p.MoveTo(f32.Pt(float32(s)*x1, float32(s)*y1))
		p.LineTo(f32.Pt(float32(s)*x2, float32(s)*y2))
		paint.FillShape(gtx.Ops, u.pal.muted, clip.Stroke{Path: p.End(), Width: w}.Op())
	}
	bar(0.25, 0.5, 0.75, 0.5)
	if !open {
		bar(0.5, 0.25, 0.5, 0.75)
	}
	return layout.Dimensions{Size: image.Pt(s, s)}
}
