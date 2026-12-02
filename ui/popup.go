package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"gioui.org/font"
	"gioui.org/font/opentype"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"munazzil/engine"
	"munazzil/mediapage"
)

// Popup is the small IDM-style «معلومات الملف» window opened when a browser
// sends a link (right-click or the video badge). It shows the address,
// category, save-as folder, a remembered-folder option and a note, with
// Start / Later / Cancel; after Start the same window shows the progress, so
// the main window never has to open. One Popup per request, each in its own
// OS window, with its own theme so windows never share a text shaper.
type Popup struct {
	u  *UI
	pu *UI // private UI value: own theme, same palette and language

	mu       sync.Mutex
	stage    int // popResolving, popReady, popRunning, popClosed
	media    bool
	url      string
	page     string
	quality  string
	name     string
	size     int64
	err      string
	dlID     string
	needFill bool
	fillName string
	fillDir  string

	nameEd, dirEd, descEd                     widget.Editor
	browse, start, later, cancel, pause, open widget.Clickable
	catBtn, openFile                          widget.Clickable
	catIdx                                    int // -1 follows the file type; else index into popCats
	closeB                                    widget.Clickable
	remember                                  widget.Bool
	autoDir                                   string // last folder the popup chose itself

	lastDone int64
	lastT    time.Time
	speed    int64

	inv    func()
	closed bool
	// auto is set by the CI harness only (MNZ_POPUP_AUTO=start): press Start
	// by itself when the popup is ready, for runs without a real mouse.
	auto bool
}

var popCats = []engine.Category{engine.CatOther, engine.CatArchives, engine.CatDocuments, engine.CatMusic, engine.CatPrograms, engine.CatVideo}

const (
	popResolving = iota
	popReady
	popRunning
	popClosed
)

// PopupTitle is the window title, also how the CI harness finds the window.
const PopupTitle = "منزّل - معلومات التحميل"

// PopupHost opens a window for p; set by main. When nil (tests) browser adds
// fall back to queueing straight away.
type PopupHost func(p *Popup)

// SetPopupHost registers the window opener.
func (u *UI) SetPopupHost(h PopupHost) { u.popupHost = h }

func (u *UI) newPopup(media bool) *Popup {
	pu := &UI{Lang: u.Lang, pal: u.pal, Dark: u.Dark}
	if face, err := opentype.Parse(cairoTTF); err == nil {
		th := material.NewTheme()
		th.Shaper = text.NewShaper(text.WithCollection([]font.FontFace{
			{Font: font.Font{Typeface: "Cairo"}, Face: face},
		}))
		pu.Th = th
	}
	p := &Popup{u: u, pu: pu, media: media, size: -1, lastT: time.Now(), catIdx: -1}
	p.nameEd.SingleLine = true
	p.dirEd.SingleLine = true
	p.descEd.SingleLine = true
	p.dirEd.SetText(p.defaultDir())
	p.auto = os.Getenv("MNZ_POPUP_AUTO") == "start"
	return p
}

func (p *Popup) settingsFile() string {
	return filepath.Join(p.u.mgr.ConfigDir(), "popup.json")
}

// defaultDir is the remembered folder when it still exists, else Downloads.
func (p *Popup) defaultDir() string {
	var s struct {
		Dir string `json:"dir"`
	}
	if b, err := os.ReadFile(p.settingsFile()); err == nil && json.Unmarshal(b, &s) == nil && s.Dir != "" {
		if st, err := os.Stat(s.Dir); err == nil && st.IsDir() {
			return s.Dir
		}
	}
	return p.u.mgr.DownloadDir()
}

func (p *Popup) hasSavedDir() bool { return p.defaultDir() != p.u.mgr.DownloadDir() }

func (p *Popup) rememberDir(dir string) {
	b, _ := json.Marshal(map[string]string{"dir": dir})
	_ = os.WriteFile(p.settingsFile(), b, 0o600)
}

// OpenLinkPopup shows the popup for a plain file link (right-click menu).
func (u *UI) OpenLinkPopup(rawurl, name string) {
	p := u.newPopup(false)
	p.url = rawurl
	p.name = name
	p.stage = popResolving
	p.nameEd.SetText(name)
	u.popupHost(p)
	go p.probe()
}

// OpenMediaPopup shows the popup for a video page (badge); the bundled tool
// turns the page into a file first.
func (u *UI) OpenMediaPopup(pageURL, quality string) {
	p := u.newPopup(true)
	p.page = pageURL
	p.url = pageURL
	p.quality = quality
	p.stage = popResolving
	u.popupHost(p)
	go p.resolve()
}

// SetInvalidate lets the window loop refresh this popup.
func (p *Popup) SetInvalidate(f func()) { p.inv = f }

// Closed reports that the window should be destroyed.
func (p *Popup) Closed() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.closed
}

func (p *Popup) poke() {
	if p.inv != nil {
		p.inv()
	}
}

func (p *Popup) probe() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := p.u.mgr.ProbeURL(ctx, p.url)
	p.mu.Lock()
	if err != nil {
		// The file may still download (some hosts refuse the probe): let the
		// user decide, but say what happened.
		p.err = err.Error()
		p.stage = popReady
	} else {
		p.size = res.Size
		if res.Filename != "" && strings.TrimSpace(p.nameEd.Text()) == "" {
			p.fillName = res.Filename
			p.needFill = true
		}
		p.stage = popReady
	}
	p.mu.Unlock()
	p.poke()
}

func (p *Popup) resolve() {
	tool := mediapage.FindTool()
	var res mediapage.Result
	var err error
	if tool == "" {
		err = fmt.Errorf("tool_missing")
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		res, err = mediapage.Resolve(ctx, tool, p.page, p.quality)
	}
	p.mu.Lock()
	if err != nil {
		p.u.logMediaError(p.page, p.quality, err)
		p.err = err.Error()
		p.stage = popReady
		p.mu.Unlock()
		p.poke()
		return
	}
	p.url = res.URL
	p.fillName = res.Filename
	p.needFill = true
	p.stage = popReady
	p.mu.Unlock()
	p.poke()
}

// begin queues the download with the chosen folder/name; startNow decides
// whether it runs immediately.
func (p *Popup) begin(startNow bool) {
	p.mu.Lock()
	if p.err != "" && p.media {
		p.mu.Unlock()
		return
	}
	raw := p.url
	media := p.media
	p.mu.Unlock()
	name := strings.TrimSpace(p.nameEd.Text())
	dir := strings.TrimSpace(p.dirEd.Text())
	desc := strings.TrimSpace(p.descEd.Text())
	remember := p.remember.Value
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		var d *engine.Download
		var err error
		if media {
			d, err = p.u.mgr.AddDirect(ctx, raw, dir, name)
		} else {
			d, err = p.u.mgr.AddWithOptions(ctx, raw, dir, name, false)
		}
		if err == nil && d != nil {
			if desc != "" {
				p.u.mgr.SetDescription(d.ID, desc)
			}
			if remember && dir != "" {
				p.rememberDir(dir)
			}
			if startNow {
				err = p.u.mgr.Start(d.ID)
			}
		}
		p.mu.Lock()
		if err != nil {
			p.err = err.Error()
		} else if startNow {
			p.err = ""
			p.dlID = d.ID
			p.stage = popRunning
		} else {
			p.closed = true
		}
		p.mu.Unlock()
		if p.u.inv != nil {
			p.u.inv()
		}
		p.poke()
	}()
}

func popupErrText(e string, media bool) string {
	l := strings.ToLower(e)
	switch {
	case strings.Contains(l, "tool_missing"):
		return "أداة الفيديو غير موجودة: ضع مجلد bin بجوار munazzil.exe"
	case strings.Contains(l, "needs_merge"):
		return "هذه الجودة تحتاج دمج صوت وصورة وهو غير متوفر. اختر جودة أقل"
	case media:
		return "تعذر تحويل الفيديو. جرّب جودة أخرى أو لاحقا. السبب في الملف media-error.log"
	case strings.Contains(l, "403"), strings.Contains(l, "forbidden"):
		return "الموقع رفض الطلب (403). قد يحتاج الرابط تسجيل دخول"
	case strings.Contains(l, "404"):
		return "الملف غير موجود (404)"
	}
	return "تعذر قراءة معلومات الملف؛ يمكنك المحاولة بزر بدء التحميل"
}

// Layout draws the popup; called from its own window loop.
func (p *Popup) Layout(gtx layout.Context, snap []engine.Info) layout.Dimensions {
	pu := p.pu
	pal := pu.pal
	p.mu.Lock()
	stage, errS, size, url, dlID := p.stage, p.err, p.size, p.url, p.dlID
	if p.needFill {
		p.nameEd.SetText(p.fillName)
		p.needFill = false
	}
	// IDM behavior: the folder follows the file type (an MP4 goes to the
	// Video folder) until the user picks another folder by hand or ticks
	// "remember this folder".
	if p.u.mgr.CategoryDirs() && !p.hasSavedDir() {
		if nm := strings.TrimSpace(p.nameEd.Text()); nm != "" {
			want := p.u.mgr.CategoryDir(nm)
			cur := strings.TrimSpace(p.dirEd.Text())
			if cur == p.autoDir || cur == p.u.mgr.DownloadDir() {
				if cur != want {
					p.dirEd.SetText(want)
				}
				p.autoDir = want
			}
		}
	}
	p.mu.Unlock()

	if p.browse.Clicked(gtx) && stage == popReady {
		start := strings.TrimSpace(p.dirEd.Text())
		go func() {
			if dir, err := pickFolder(start); err == nil && dir != "" {
				p.mu.Lock()
				p.dirEd.SetText(dir)
				p.mu.Unlock()
				p.poke()
			}
		}()
	}
	if p.catBtn.Clicked(gtx) && stage == popReady {
		// IDM's category box: pick a category and the save-as folder follows.
		p.catIdx = (p.catIdx + 1) % len(popCats)
		c := popCats[p.catIdx]
		d := p.u.mgr.DownloadDir()
		if f := c.FolderName(); f != "" {
			d = filepath.Join(d, f)
		}
		p.dirEd.SetText(d)
		p.autoDir = "manual"
	}
	if p.cancel.Clicked(gtx) || p.closeB.Clicked(gtx) {
		p.mu.Lock()
		p.closed = true
		p.mu.Unlock()
	}
	if stage == popReady && !(errS != "" && p.media) {
		if p.start.Clicked(gtx) || p.auto {
			p.auto = false
			p.begin(true)
		}
		if p.later.Clicked(gtx) {
			p.begin(false)
		}
	}
	var info *engine.Info
	for i := range snap {
		if snap[i].ID == dlID && dlID != "" {
			info = &snap[i]
		}
	}
	if info != nil {
		if p.pause.Clicked(gtx) {
			if info.Status == engine.StatusRunning {
				p.u.mgr.Pause(info.ID)
			} else if info.Status != engine.StatusDone {
				_ = p.u.mgr.Start(info.ID)
			}
		}
		if p.openFile.Clicked(gtx) && info.Status == engine.StatusDone {
			popupOpenFile(filepath.Join(info.Dir, info.Filename))
		}
		if p.open.Clicked(gtx) {
			popupOpenDir(info.Dir, info.Filename, info.Status == engine.StatusDone)
		}
		now := time.Now()
		if dt := now.Sub(p.lastT).Seconds(); dt >= 0.5 {
			s := int64(float64(info.Done-p.lastDone) / dt)
			if s < 0 || info.Status != engine.StatusRunning {
				s = 0
			}
			p.speed = (p.speed*2 + s) / 3
			p.lastDone, p.lastT = info.Done, now
		}
	}

	edit := func(ed *widget.Editor, hint string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return fillRounded(gtx, 6, pal.bg, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(7)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					e := material.Editor(pu.Th, ed, hint)
					e.Color = pal.text
					e.HintColor = pal.muted
					e.TextSize = unit.Sp(13)
					return e.Layout(gtx)
				})
			})
		}
	}
	sp := func(h int) layout.FlexChild { return layout.Rigid(layout.Spacer{Height: unit.Dp(h)}.Layout) }
	lab := func(s string) layout.FlexChild {
		return layout.Rigid(pu.lbl(12, pal.muted, s, text.End, 1))
	}
	btn := func(b *widget.Clickable, s string, primary bool) layout.FlexChild {
		bg, fg := pal.cardHi, pal.text
		if primary {
			bg, fg = pal.accent, pal.onAccent
		}
		return layout.Rigid(pu.smallBtn(b, s, bg, fg))
	}
	gap := layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout)

	var kids []layout.FlexChild
	kids = append(kids,
		layout.Rigid(pu.lbl(14, pal.text, "تحميل بواسطة منزّل", text.End, 1)),
		sp(4),
		layout.Rigid(pu.lbl(11, pal.muted, url, text.End, 2)),
		sp(6),
	)
	switch stage {
	case popResolving:
		msg := "جارٍ قراءة معلومات الملف..."
		if p.media {
			msg = "جارٍ تجهيز الفيديو (قد يأخذ دقيقة)..."
		}
		kids = append(kids, layout.Rigid(pu.lbl(13, pal.accent, msg, text.End, 1)), sp(10),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, layout.Rigid(pu.smallBtn(&p.cancel, "إلغاء", pal.cardHi, pal.text)))
			}))
	case popReady:
		if errS != "" {
			kids = append(kids, layout.Rigid(pu.lbl(12, pal.red, popupErrText(errS, p.media), text.End, 3)), sp(6))
		}
		nm := strings.TrimSpace(p.nameEd.Text())
		sizeText := "غير معروف"
		if size >= 0 {
			sizeText = humanBytes(size)
		}
		kids = append(kids,
			lab("حفظ باسم"), sp(3), layout.Rigid(edit(&p.nameEd, "")), sp(5),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				cn := catArabic(nm)
				if p.catIdx >= 0 {
					cn = catArabic("x" + map[engine.Category]string{engine.CatArchives: ".zip", engine.CatDocuments: ".pdf", engine.CatMusic: ".mp3", engine.CatPrograms: ".exe", engine.CatVideo: ".mp4"}[popCats[p.catIdx]])
				}
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(pu.smallBtn(&p.catBtn, "تغيير الفئة", pal.cardHi, pal.text)),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Flexed(1, pu.lbl(12, pal.text, "الفئة: "+cn+"    الحجم: "+sizeText, text.End, 1)))
			}), sp(5),
			lab("حفظ في"), sp(3),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(pu.smallBtn(&p.browse, "استعراض…", pal.cardHi, pal.text)),
					gap,
					layout.Flexed(1, edit(&p.dirEd, "")),
				)
			}),
			sp(4),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				c := material.CheckBox(pu.Th, &p.remember, "تذكر هذا المجلد للتحميلات القادمة")
				c.Color = pal.text
				c.TextSize = unit.Sp(12)
				return c.Layout(gtx)
			}),
			sp(4), lab("وصف (اختياري)"), sp(3), layout.Rigid(edit(&p.descEd, "")), sp(10),
		)
		row := []layout.FlexChild{btn(&p.cancel, "إلغاء", false), gap, btn(&p.later, "تحميل لاحقا", false), gap}
		if !(errS != "" && p.media) {
			row = append(row, btn(&p.start, "بدء التحميل", true))
		}
		kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, row...)
		}))
	case popRunning:
		name, done, tot, status := "", int64(0), int64(-1), engine.StatusQueued
		errMsg := ""
		if info != nil {
			name, done, tot, status, errMsg = info.Filename, info.Done, info.Size, info.Status, info.Err
		}
		frac := float32(0)
		if tot > 0 {
			frac = float32(done) / float32(tot)
		}
		if status == engine.StatusDone {
			frac = 1
		}
		stText := map[engine.Status]string{
			engine.StatusQueued: "في الانتظار", engine.StatusRunning: "جارٍ التحميل",
			engine.StatusPaused: "متوقف مؤقتا", engine.StatusDone: "اكتمل التحميل ✓", engine.StatusError: "فشل التحميل",
		}[status]
		line := stText
		if status == engine.StatusRunning {
			line += "  •  " + humanBytes(p.speed) + "/s"
		}
		sz := humanBytes(done)
		if tot > 0 {
			sz += " / " + humanBytes(tot)
		}
		pct := fmt.Sprintf("%d%%", int(frac*100))
		pauseLbl := "إيقاف مؤقت"
		if status != engine.StatusRunning {
			pauseLbl = "استئناف"
		}
		kids = append(kids,
			layout.Rigid(pu.lbl(13, pal.text, name, text.End, 2)), sp(8),
			layout.Rigid(progressBar(pal, frac, status == engine.StatusDone)), sp(5),
			layout.Rigid(pu.lbl(12, pal.text, pct+"   "+sz, text.End, 1)),
			layout.Rigid(pu.lbl(12, pal.muted, line, text.End, 1)),
		)
		if info != nil {
			kids = append(kids, layout.Rigid(pu.lbl(11, pal.muted, "المحفوظ في: "+filepath.Join(info.Dir, info.Filename), text.End, 2)))
		}
		if status == engine.StatusError && errMsg != "" {
			kids = append(kids, layout.Rigid(pu.lbl(11, pal.red, pu.friendlyErr(errMsg), text.End, 2)))
		}
		row := []layout.FlexChild{btn(&p.closeB, "إغلاق", false), gap, btn(&p.open, "فتح المجلد", false)}
		if status != engine.StatusDone {
			row = append(row, gap, btn(&p.pause, pauseLbl, false))
		} else {
			row = append(row, gap, btn(&p.openFile, "فتح الملف", true))
		}
		kids = append(kids, sp(10), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, row...)
		}))
	}
	// RTL: buttons and rows align to the right edge.
	gtx.Locale.Direction = system.RTL
	paint.Fill(gtx.Ops, pal.card)
	return layout.UniformInset(unit.Dp(14)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.End}.Layout(gtx, kids...)
	})
}

func progressBar(pal palette, frac float32, done bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		w := gtx.Constraints.Max.X
		h := gtx.Dp(12)
		track := image.Rectangle{Max: image.Pt(w, h)}
		paint.FillShape(gtx.Ops, pal.track, clip.UniformRRect(track, h/2).Op(gtx.Ops))
		fw := int(float32(w) * frac)
		if fw > 0 {
			c := pal.accent
			if done {
				c = pal.green
			}
			paint.FillShape(gtx.Ops, c, clip.UniformRRect(image.Rectangle{Max: image.Pt(fw, h)}, h/2).Op(gtx.Ops))
		}
		return layout.Dimensions{Size: image.Pt(w, h)}
	}
}

func catArabic(name string) string {
	switch engine.Categorize(name) {
	case engine.CatVideo:
		return "فيديو"
	case engine.CatMusic:
		return "موسيقى"
	case engine.CatArchives:
		return "مضغوطة"
	case engine.CatDocuments:
		return "مستندات"
	case engine.CatPrograms:
		return "برامج"
	}
	return "أخرى"
}

func popupOpenFile(path string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	_ = cmd.Start()
}

func popupOpenDir(dir, name string, done bool) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		if done {
			cmd = exec.Command("explorer", "/select,", filepath.Join(dir, name))
		} else {
			cmd = exec.Command("explorer", dir)
		}
	case "darwin":
		cmd = exec.Command("open", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	_ = cmd.Start()
}
