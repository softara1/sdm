package ui

import (
	"gioui.org/layout"
	"gioui.org/widget"
	"math/bits"
	"munazzil/engine"
	"sort"
	"strings"
)

type listSortColumn uint8

const (
	sortOriginal listSortColumn = iota
	sortName
	sortStatus
	sortSize
	sortProgress
)

type listSortState struct {
	column     listSortColumn
	descending bool
	buttons    [4]widget.Clickable
}

func (u *UI) toggleListSort(column listSortColumn) {
	if u.sorting.column == column {
		u.sorting.descending = !u.sorting.descending
	} else {
		u.sorting.column = column
		u.sorting.descending = false
	}
	// Reset only scrolling, never selection. Rows continue to be keyed by ID.
	u.list.Position.First = 0
	u.list.Position.Offset = 0
	// The chosen view order survives restarts like the theme does.
	u.saveSettings()
}

// sortedList returns a copy: view sorting must never reorder engine snapshots,
// queue membership, or download start order. Equal items keep source order.
func sortedList(items []engine.Info, column listSortColumn, descending bool) []engine.Info {
	out := append([]engine.Info(nil), items...)
	if column == sortOriginal {
		return out
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if column == sortSize || column == sortProgress {
			// Unknown totals always belong last, in either sort direction.
			ak, bk := a.Size >= 0, b.Size >= 0
			if ak != bk {
				return ak
			}
			if !ak {
				return false
			}
		}
		cmp := 0
		switch column {
		case sortName:
			cmp = strings.Compare(strings.ToLower(a.Filename), strings.ToLower(b.Filename))
		case sortStatus:
			cmp = compareInt64(int64(statusSortRank(a.Status)), int64(statusSortRank(b.Status)))
		case sortSize:
			cmp = compareInt64(a.Size, b.Size)
		case sortProgress:
			cmp = compareProgress(a, b)
		}
		if descending {
			return cmp > 0
		}
		return cmp < 0
	})
	return out
}
func compareInt64(a, b int64) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}
func statusSortRank(s engine.Status) int {
	switch s {
	case engine.StatusRunning:
		return 0
	case engine.StatusQueued:
		return 1
	case engine.StatusPaused:
		return 2
	case engine.StatusError:
		return 3
	case engine.StatusDone:
		return 4
	default:
		return 5
	}
}
func progressFraction(in engine.Info) (uint64, uint64) {
	if in.Status == engine.StatusDone {
		return 1, 1
	}
	if in.Size <= 0 || in.Done <= 0 {
		return 0, 1
	}
	if in.Done >= in.Size {
		return 1, 1
	}
	return uint64(in.Done), uint64(in.Size)
}
func compareProgress(a, b engine.Info) int {
	an, ad := progressFraction(a)
	bn, bd := progressFraction(b)
	// 128-bit cross-products avoid overflow for very large file lengths and
	// rounding ties from floating-point percentages.
	ah, al := bits.Mul64(an, bd)
	bh, bl := bits.Mul64(bn, ad)
	if ah < bh {
		return -1
	}
	if ah > bh {
		return 1
	}
	if al < bl {
		return -1
	}
	if al > bl {
		return 1
	}
	return 0
}
func (u *UI) sortHeader(column listSortColumn, key string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		button := &u.sorting.buttons[int(column)-1]
		label := u.t(key)
		if u.sorting.column == column {
			if u.sorting.descending {
				label += " ↓"
			} else {
				label += " ↑"
			}
		}
		return button.Layout(gtx, u.lbl(11, u.pal.text, label, u.align(), 1))
	}
}
