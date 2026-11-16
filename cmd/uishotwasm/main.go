//go:build js

// uishotwasm renders Munazzil's real UI layout with synthetic data in a
// browser, so headless Chrome can screenshot it.
package main

import (
	_ "embed"
	"strings"

	"net/url"

	"gioui.org/app"
	"gioui.org/op"
	"syscall/js"

	"munazzil/engine"
	"munazzil/ui"
)

//go:embed testfonts/Amiri-Regular.ttf
var amiriTTF []byte

//go:embed testfonts/CairoStatic-Regular.ttf
var cairoStaticTTF []byte

var testLines = []string{
	"منزّل",
	"تنزيل",
	"إيقاف",
	"إيقاف الكل",
	"استئناف الكل",
	"نسخة تجريبية · فريق سودان نت",
	"ألصق رابط التحميل هنا…",
	"يُحمّل الآن",
	"متوقف مؤقتاً",
	"مكتمل",
	"خطأ",
	"في الانتظار",
	"أغاني سودانية.mp3",
	"أرشيف قديم.zip",
	"7.0 MB · حجم غير معروف · 512.0 KB/s",
	"متبقٍ 1:23:45",
	"فريق سودان نت © 2026 · مجاني ومفتوح المصدر · بلا إعلانات ولا تتبع",
	"لا إله إلا الله",
	"برنامج التشغيل (النهائي) v2.1.exe",
}

func param(q, name string) string {
	v, _ := url.QueryUnescape(q)
	for _, part := range strings.Split(strings.TrimPrefix(v, "?"), "&") {
		if strings.HasPrefix(part, name+"=") {
			return strings.TrimPrefix(part, name+"=")
		}
	}
	return ""
}

func main() {
	q := js.Global().Get("location").Get("search").String()
	var u *ui.UI
	var err error
	switch {
	case strings.Contains(q, "font=amiri"):
		u, err = ui.NewWithFont(amiriTTF, nil)
	case strings.Contains(q, "font=cairostatic"):
		u, err = ui.NewWithFont(cairoStaticTTF, nil)
	default:
		u, err = ui.New(nil)
	}
	if err != nil {
		panic(err)
	}
	if strings.Contains(q, "lang=en") {
		u.Lang = "en"
	}
	if strings.Contains(q, "theme=dark") {
		u.SetDarkForTest(true)
	}
	if strings.Contains(q, "settings=1") {
		u.OpenSettingsForTest()
	}
	if strings.Contains(q, "dialog=1") {
		u.OpenAddDialogForTest()
	}
	if strings.Contains(q, "dialog=info") {
		// Synthetic values: the harness has no network, so the probe
		// cannot supply real ones.
		u.OpenInfoDialogForTest("https://example.org/files/linux-6.9.1.tar.xz", "linux-6.9.1.tar.xz", "C:\\Users\\almoatn\\Downloads", 139800000)
	}
	if strings.Contains(q, "menu=tasks") {
		u.OpenMenuForTest(0)
	}
	if strings.Contains(q, "menu=dl") {
		u.OpenMenuForTest(1)
	}
	if strings.Contains(q, "schedrow=1") {
		u.SetSchedVisibleForTest(true)
	}
	if strings.Contains(q, "menu=view") {
		u.OpenMenuForTest(2)
	}
	if strings.Contains(q, "menu=help") {
		u.OpenMenuForTest(3)
	}
	if strings.Contains(q, "sel=1") {
		u.SelectRowForTest("6")
	}
	if strings.Contains(q, "hidecats=1") {
		u.SetCatsHiddenForTest(true)
	}
	if strings.Contains(q, "batch=1") {
		u.OpenBatchForTest()
	}
	if s := param(q, "search"); s != "" {
		u.SetSearchForTest(s)
	}
	if s := param(q, "cat"); s != "" {
		u.SetCategoryForTest(s)
	}
	if strings.Contains(q, "queues=1") {
		u.SetQueuesForTest([]engine.QueueInfo{
			{ID: "main", Name: "الطابور الرئيسي", Count: 3, Running: true, MaxConcurrent: 1},
			{ID: "q-music", Name: "طابور الموسيقى", Count: 2, MaxConcurrent: 1},
		})
	}
	snap := []engine.Info{
		{ID: "1", Filename: "تعريف كرت الشاشة.exe", Size: 48234500, Done: 28940700, Status: engine.StatusRunning, Resumable: true},
		{ID: "2", Filename: "linux-6.9.1.tar.xz", Size: 139810133, Done: 41943040, Status: engine.StatusPaused, Resumable: true},
		{ID: "3", Filename: "أغاني 2026.mp3", Size: 9437184, Done: 9437184, Status: engine.StatusDone, Resumable: true},
		{ID: "4", Filename: "أرشيف قديم.zip", Size: 104857600, Done: 5242880, Status: engine.StatusError, Err: "server returned 403, expected 206", Resumable: true},
		{ID: "5", Filename: "live-stream.mp4", Size: -1, Done: 7340032, Status: engine.StatusRunning},
		{ID: "6", Filename: "tafsir-al-quran-complete-edition-part-1-of-4-high-quality-320kbps-final-release.mp3", Size: 734003200, Done: 104857600, Status: engine.StatusRunning, Resumable: true},
		{ID: "7", Filename: "خطبة الجمعة.docx", Size: 2097152, Done: 2097152, Status: engine.StatusDone, Resumable: true},
		{ID: "8", Filename: "مباراة الهلال.mp4", Size: 734003200, Done: 209715200, Status: engine.StatusRunning, Resumable: true},
	}
	speeds := map[string]int64{"1": 1835008, "5": 524288, "6": 943718}
	if strings.Contains(q, "longurl=1") {
		u.SetURLForTest("https://files.example.com/very/long/download/path/with/many/segments/archive-2026-final-v2.zip?token=AbCdEf123456&expires=1731800000")
	}
	test := strings.Contains(q, "test=1")
	go func() {
		w := new(app.Window)
		var ops op.Ops
		for {
			switch e := w.Event().(type) {
			case app.DestroyEvent:
				return
			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)
				if test {
					u.RenderTextTest(gtx, testLines)
				} else {
					u.Layout(gtx, snap, speeds)
				}
				e.Frame(gtx.Ops)
			}
		}
	}()
	app.Main()
}
