//go:build inputdiagnostic

package ui

import (
	"encoding/json"
	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"os"
	"time"
)

// LayoutInputDiagnostic reuses the production editors, hit areas, steppers,
// save handling and validation. No menu, URL or download action is exposed.
// The caller must pass a UI created with a disposable diagnostic manager.
func (u *UI) LayoutInputDiagnostic(gtx layout.Context) layout.Dimensions {
	paint.Fill(gtx.Ops, u.pal.bg)
	u.syncQueueLimits()
	for u.limitsSave.Clicked(gtx) {
		u.applyQueueLimits()
	}
	return layout.UniformInset(unit.Dp(20)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(u.lbl(21, u.pal.text, "منزّل - اختبار إدخال فقط", u.align(), 1)),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
			layout.Rigid(u.lbl(13, u.pal.muted, "اختبار منفصل. لا يقرأ إعدادات نسختك ولا يبدأ أي تنزيل.", u.align(), 2)),
			layout.Rigid(u.lbl(13, u.pal.text, "١. انقر وسط خانة الملفات واكتب 3، ثم خانة الإعادات واكتب 2، ثم احفظ.", u.align(), 2)),
			layout.Rigid(u.lbl(13, u.pal.text, "٢. اكتب 9 في خانة الملفات واحفظ. يجب رفضها وبقاء المحفوظ 3 و2.", u.align(), 2)),
			layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
			layout.Rigid(u.queueLimitsRow(u.Lang == "ar")),
			layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
			layout.Rigid(u.lbl(12, u.pal.muted, "عند التعديل استخدم Ctrl+A بعد النقر، ثم اكتب الرقم. أغلق النافذة عند الانتهاء.", u.align(), 2)),
			layout.Rigid(u.lbl(12, u.pal.muted, "الإغلاق العادي يمسح بيانات هذا الاختبار المؤقتة. نسختك الحالية لا تتغير.", u.align(), 2)),
		)
	})
}

// WriteInputDiagnosticState observes real event processing. It cannot set
// focus, text or saved values, and is compiled only into the diagnostic.
func (u *UI) WriteInputDiagnosticState(gtx layout.Context, path string) {
	if path == "" {
		return
	}
	q := u.activeQueueInfo()
	b, _ := json.Marshal(struct {
		Concurrent        string `json:"concurrent"`
		Retries           string `json:"retries"`
		ConcurrentFocused bool   `json:"concurrent_focused"`
		RetriesFocused    bool   `json:"retries_focused"`
		SavedConcurrent   int    `json:"saved_concurrent"`
		SavedRetries      int    `json:"saved_retries"`
		Invalid           bool   `json:"invalid"`
		Frame             int64  `json:"frame"`
	}{u.concurrentEd.Text(), u.retriesEd.Text(), gtx.Focused(&u.concurrentEd), gtx.Focused(&u.retriesEd), q.MaxConcurrent, q.MaxRetries, u.limitsBad, time.Now().UnixNano()})
	// A single writer, direct reader retries transient partial JSON; Windows
	// Rename cannot replace an existing open destination atomically.
	_ = os.WriteFile(path, b, 0600)
}
