package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"gioui.org/font/gofont"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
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
	audioURL string
	page     string
	quality  string
	formatID string // panel row picked; wins over quality when set
	name     string
	size     int64
	err      string
	dlID     string
	needFill bool
	probedOK bool
	fillName string
	fillDir  string

	nameEd, dirEd, descEd                     widget.Editor
	browse, start, later, cancel, pause, open widget.Clickable
	catBtn, openFile                          widget.Clickable
	catIdx                                    int // -1 follows the file type; else index into popCats
	closeB                                    widget.Clickable
	// progress window (IDM-like): tabs, details, speed limit, on-complete
	tabBtn      [3]widget.Clickable
	tabIdx      int
	hideDet     bool
	detBtn      widget.Clickable
	cancelRun   widget.Clickable
	openWith    widget.Clickable
	limitEd     widget.Editor
	limitApply  widget.Clickable
	limitMsg    string
	afterBtn    [3]widget.Clickable
	afterSel    int // 0 nothing, 1 open folder, 2 open file
	skipDone    widget.Bool
	doneHandled bool
	remember    widget.Bool
	autoDir     string // last folder the popup chose itself

	lastDone int64
	lastT    time.Time
	speed    int64

	// First-run video-tool fetch (yt-dlp): shown inside the resolving stage.
	toolFetch           bool
	toolDone, toolTotal int64

	// Per-connection live speed, keyed by each segment's Start offset.
	segPrev  map[int64]segSample
	segSpeed map[int64]int64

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
		th.Shaper = text.NewShaper(text.WithCollection(append([]font.FontFace{
			{Font: font.Font{Typeface: "Cairo"}, Face: face},
		}, gofont.Collection()...)))
		pu.Th = th
	}
	p := &Popup{u: u, pu: pu, media: media, size: -1, lastT: time.Now(), catIdx: -1}
	p.nameEd.SingleLine = true
	p.dirEd.SingleLine = true
	p.descEd.SingleLine = true
	p.limitEd.SingleLine = true
	p.limitEd.SetText("0")
	p.skipDone.Value = p.readSetting("skip_done") == "1"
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

func (p *Popup) readSetting(k string) string {
	m := map[string]string{}
	if b, err := os.ReadFile(p.settingsFile()); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m[k]
}

func (p *Popup) writeSetting(k, v string) {
	m := map[string]string{}
	if b, err := os.ReadFile(p.settingsFile()); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	m[k] = v
	b, _ := json.Marshal(m)
	_ = os.WriteFile(p.settingsFile(), b, 0o600)
}

func (p *Popup) rememberDir(dir string) { p.writeSetting("dir", dir) }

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
func (u *UI) OpenMediaPopup(pageURL, quality, formatID string) {
	p := u.newPopup(true)
	p.page = pageURL
	p.url = pageURL
	p.quality = quality
	p.formatID = formatID
	p.stage = popResolving
	u.popupHost(p)
	go p.resolve()
}

// SetInvalidate lets the window loop refresh this popup.
func (p *Popup) SetInvalidate(f func()) { p.inv = f }

// Closed reports that the window should be destroyed.
// WantSize is the window size (dp) the popup wants right now: a compact
// IDM-style file-info dialog first, the roomy progress window afterwards.
func (p *Popup) WantSize() (int, int) {
	p.mu.Lock()
	st, hasErr := p.stage, p.err != ""
	p.mu.Unlock()
	if st == popRunning {
		return 700, 500
	}
	if hasErr {
		return 560, 340
	}
	return 560, 300
}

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
	tool := p.u.ensureVideoTool(p)
	var res mediapage.Result
	var err error
	if tool == "" {
		err = fmt.Errorf("tool_fetch_failed")
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		if p.formatID != "" {
			res, err = mediapage.ResolveFormat(ctx, tool, p.page, p.formatID)
		} else {
			res, err = mediapage.Resolve(ctx, tool, p.page, p.quality)
		}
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
	p.audioURL = res.AudioURL
	p.fillName = res.Filename
	p.mu.Unlock()
	// Ask the file host for size and range support so the download can use
	// several connections like IDM; if it refuses, fall back to one stream.
	pctx, pcancel := context.WithTimeout(context.Background(), 15*time.Second)
	pr, perr := p.u.mgr.ProbeURL(pctx, res.URL)
	pcancel()
	p.mu.Lock()
	if perr == nil {
		p.probedOK = true
		p.size = pr.Size
	}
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
	audioURL := p.audioURL
	probedOK := p.probedOK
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
		if media && (!probedOK || audioURL != "") {
			d, err = p.u.mgr.AddDirectPair(ctx, raw, audioURL, dir, name)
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
	case strings.Contains(l, "web_page"):
		return "هذا الرابط يفتح صفحة ويب وليس ملفا. افتح الصفحة في المتصفح واضغط رابط التحميل الحقيقي (أو سجّل الدخول أولا)"
	case strings.Contains(l, "tool_fetch_failed"), strings.Contains(l, "tool_missing"):
		return "تعذّر تجهيز أداة الفيديو (تحتاج إنترنت لأول مرة). تحقق من الاتصال ثم أعد المحاولة"
	case strings.Contains(l, "needs_merge"):
		return "هذه الجودة تحتاج دمج صوت وصورة وهو غير متوفر. اختر جودة أقل"
	case mediapage.NeedsSignIn(e):
		return "يوتيوب يطلب تأكيد أنك لست روبوتا. افتح يوتيوب في متصفحك (إيدج أو كروم أو فايرفوكس) وسجّل الدخول ثم أعد المحاولة"
	case strings.Contains(l, "requested format is not available"), strings.Contains(l, "no_direct_url"):
		return "هذه الجودة غير متوفرة كملف واحد. جرّب جودة أخرى (360p) أو صوت فقط"
	case strings.Contains(l, "private"), strings.Contains(l, "unavailable"), strings.Contains(l, "removed"):
		return "الفيديو خاص أو غير متاح في بلدك أو محذوف"
	case strings.Contains(l, "urlopen"), strings.Contains(l, "getaddrinfo"), strings.Contains(l, "timed out"), strings.Contains(l, "connection"):
		return "تعذر الاتصال بالموقع. تأكد من الإنترنت وأعد المحاولة"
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
		for i := range p.tabBtn {
			if p.tabBtn[i].Clicked(gtx) {
				p.tabIdx = i
			}
		}
		for i := range p.afterBtn {
			if p.afterBtn[i].Clicked(gtx) {
				p.afterSel = i
			}
		}
		if p.detBtn.Clicked(gtx) {
			p.hideDet = !p.hideDet
		}
		if p.limitApply.Clicked(gtx) {
			kb, err := strconv.ParseInt(strings.TrimSpace(p.limitEd.Text()), 10, 64)
			if err != nil || kb < 0 {
				p.limitMsg = "اكتب رقما صحيحا (0 = بلا حد)"
			} else {
				p.u.mgr.Limiter.SetRate(kb * 1024)
				if kb == 0 {
					p.limitMsg = "أُلغي تحديد السرعة"
				} else {
					p.limitMsg = fmt.Sprintf("السرعة القصوى الآن %d KB/s", kb)
				}
			}
		}
		if p.cancelRun.Clicked(gtx) {
			if info.Status != engine.StatusDone {
				p.u.mgr.Remove(info.ID, true)
			}
			p.mu.Lock()
			p.closed = true
			p.mu.Unlock()
		}
		if p.openWith.Clicked(gtx) && info.Status == engine.StatusDone {
			popupOpenWith(filepath.Join(info.Dir, info.Filename))
		}
		if p.skipDone.Update(gtx) {
			v := "0"
			if p.skipDone.Value {
				v = "1"
			}
			p.writeSetting("skip_done", v)
		}
		if info.Status == engine.StatusDone && !p.doneHandled {
			p.doneHandled = true
			switch p.afterSel {
			case 1:
				popupOpenDir(info.Dir, info.Filename, true)
			case 2:
				popupOpenFile(filepath.Join(info.Dir, info.Filename))
			}
			if p.skipDone.Value {
				p.mu.Lock()
				p.closed = true
				p.mu.Unlock()
			}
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
			// Per-connection speeds from the same sampling tick. A segment
			// keeps its Start across re-splits, so it is a stable key; new
			// split children simply appear with no history yet.
			if p.segPrev == nil {
				p.segPrev = map[int64]segSample{}
				p.segSpeed = map[int64]int64{}
			}
			for _, sg := range info.Segs {
				if prev, ok := p.segPrev[sg.Start]; ok {
					pdt := now.Sub(prev.t).Seconds()
					if pdt > 0 {
						ps := int64(float64(sg.Done-prev.done) / pdt)
						if ps < 0 || info.Status != engine.StatusRunning {
							ps = 0
						}
						p.segSpeed[sg.Start] = (p.segSpeed[sg.Start]*2 + ps) / 3
					}
				}
				p.segPrev[sg.Start] = segSample{done: sg.Done, t: now}
			}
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
		if p.toolFetch {
			msg = "أول مرة: جارٍ تحميل أداة الفيديو من مصدرها الرسمي والتحقق منها..."
			if p.toolTotal > 0 {
				msg += fmt.Sprintf(" %s / %s", humanBytes(p.toolDone), humanBytes(p.toolTotal))
			} else if p.toolDone > 0 {
				msg += " " + humanBytes(p.toolDone)
			}
		}
		kids = append(kids, layout.Rigid(pu.lbl(13, pal.accent, msg, text.End, 1)), sp(10),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, layout.Rigid(pu.smallBtn(&p.cancel, "إلغاء", pal.cardHi, pal.text)))
			}))
	case popReady:
		if errS != "" {
			kids = append(kids, layout.Rigid(pu.lbl(12, pal.red, popupErrText(errS, p.media), text.End, 3)))
			if p.media {
				raw := errS
				if len(raw) > 140 {
					raw = raw[:140]
				}
				kids = append(kids, layout.Rigid(pu.lbl(10, pal.muted, raw, text.Start, 2)))
			}
			kids = append(kids, sp(6))
		}
		ar := p.u.Lang == "ar"
		tx := func(a, e string) string {
			if ar {
				return a
			}
			return e
		}
		al := text.Start
		if ar {
			al = text.End
		}
		nm := strings.TrimSpace(p.nameEd.Text())
		sizeText := tx("غير معروف", "Unknown")
		if size >= 0 {
			sizeText = humanBytes(size)
		}
		cn := catArabic(nm)
		if p.catIdx >= 0 {
			cn = catArabic("x" + map[engine.Category]string{engine.CatArchives: ".zip", engine.CatDocuments: ".pdf", engine.CatMusic: ".mp3", engine.CatPrograms: ".exe", engine.CatVideo: ".mp4"}[popCats[p.catIdx]])
		}
		if !ar {
			cn = map[string]string{"مضغوطة": "Compressed", "مستندات": "Documents", "موسيقى": "Music", "برامج": "Programs", "فيديو": "Video"}[cn]
			if cn == "" {
				cn = "General"
			}
		}
		cedit := func(ed *widget.Editor) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return fillRounded(gtx, 3, pal.sep, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(unit.Dp(1)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return fillRounded(gtx, 2, pal.bg, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return layout.Inset{Top: unit.Dp(3), Bottom: unit.Dp(3), Left: unit.Dp(6), Right: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								e := material.Editor(pu.Th, ed, "")
								e.Color = pal.text
								e.HintColor = pal.muted
								e.TextSize = unit.Sp(12)
								return e.Layout(gtx)
							})
						})
					})
				})
			}
		}
		mini := func(b *widget.Clickable, s string) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				return p.u.dlgBtn(b, s, 30)(gtx)
			}
		}
		frow := func(label string, field layout.Widget, extra layout.Widget) layout.FlexChild {
			return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				lw := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Dp(64)
					gtx.Constraints.Max.X = gtx.Dp(64)
					return pu.lbl(12, pal.text, label, al, 1)(gtx)
				})
				kids := []layout.FlexChild{lw, layout.Flexed(1, field)}
				if extra != nil {
					kids = append(kids, layout.Rigid(layout.Spacer{Width: unit.Dp(4)}.Layout), layout.Rigid(extra))
				}
				if ar { // real right-to-left: label on the right edge, extra button on the left
					for i, j := 0, len(kids)-1; i < j; i, j = i+1, j-1 {
						kids[i], kids[j] = kids[j], kids[i]
					}
				}
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
			})
		}
		sp4 := layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout)
		catField := func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return p.catBtn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return fillRounded(gtx, 3, pal.sep, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(unit.Dp(1)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return fillRounded(gtx, 2, pal.bg, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4), Left: unit.Dp(6), Right: unit.Dp(6)}.Layout(gtx,
								pu.lbl(12, pal.text, cn+"  ▾", al, 1))
						})
					})
				})
			})
		}
		urlShown := url
		urlBox := func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return fillRounded(gtx, 3, pal.sep, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(1)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return fillRounded(gtx, 2, pal.bg, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4), Left: unit.Dp(6), Right: unit.Dp(6)}.Layout(gtx,
							pu.ltrLabel(11, pal.muted, urlShown))
					})
				})
			})
		}
		fields := layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				frow("URL", urlBox, nil), sp4,
				frow(tx("الفئة", "Category"), catField, nil), sp4,
				frow(tx("حفظ باسم", "Save as"), cedit(&p.nameEd), nil), sp4,
				frow(tx("حفظ في", "Save to"), cedit(&p.dirEd), mini(&p.browse, "...")), sp4,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if ar {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return layout.E.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							c := material.CheckBox(pu.Th, &p.remember, tx("تذكر هذا المسار للتحميلات القادمة", "Remember this path for the next downloads"))
							c.Color = pal.text
							c.TextSize = unit.Sp(11)
							c.Size = unit.Dp(16)
							return c.Layout(gtx)
						})
					}
					c := material.CheckBox(pu.Th, &p.remember, tx("تذكر هذا المسار للتحميلات القادمة", "Remember this path for the next downloads"))
					c.Color = pal.text
					c.TextSize = unit.Sp(11)
					c.Size = unit.Dp(16)
					return c.Layout(gtx)
				}), sp4,
				frow(tx("وصف", "Description"), cedit(&p.descEd), nil),
			)
		})
		side := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Dp(84)
			gtx.Constraints.Max.X = gtx.Dp(84)
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(layout.Spacer{Height: unit.Dp(26)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return drawPict(gtx, filePict(nm), 48) }),
				sp4,
				layout.Rigid(pu.lbl(12, pal.text, sizeText, text.Middle, 1)))
		})
		bw := 118
		bt := func(b *widget.Clickable, label string, primary bool) layout.FlexChild {
			return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if primary {
					gtx.Constraints.Min.X = gtx.Dp(unit.Dp(bw))
					gtx.Constraints.Max.X = gtx.Constraints.Min.X
					return pu.smallBtn(b, label, pal.accent, pal.onAccent)(gtx)
				}
				return p.u.dlgBtn(b, label, bw)(gtx)
			})
		}
		brow := []layout.FlexChild{}
		if !(errS != "" && p.media) {
			brow = append(brow, bt(&p.start, tx("بدء التحميل", "Start Download"), true), gap)
		}
		brow = append(brow, bt(&p.later, tx("التحميل لاحقا", "Download Later"), false), gap, bt(&p.cancel, tx("إلغاء الأمر", "Cancel"), false))
		kids = kids[:0]
		if errS != "" {
			kids = append(kids, layout.Rigid(pu.lbl(11, pal.red, popupErrText(errS, p.media), al, 2)), sp(4))
		}
		kids = append(kids,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if ar {
					return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, fields, layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout), side)
				}
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, side, layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout), fields)
			}), sp(8),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if ar { // Start Download is the right-most button, like IDM in Arabic
					for i, j := 0, len(brow)-1; i < j; i, j = i+1, j-1 {
						brow[i], brow[j] = brow[j], brow[i]
					}
					return layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceStart}.Layout(gtx, brow...)
				}
				return layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceEnd}.Layout(gtx, brow...)
			}))
	case popRunning:
		name, done, tot, status := "", int64(0), int64(-1), engine.StatusQueued
		errMsg := ""
		var segs []engine.Segment
		resum := false
		if info != nil {
			name, done, tot, status, errMsg = info.Filename, info.Done, info.Size, info.Status, info.Err
			segs, resum = info.Segs, info.Resumable
		}
		frac := float32(0)
		if tot > 0 {
			frac = float32(done) / float32(tot)
		}
		if status == engine.StatusDone {
			frac = 1
		}
		stText := map[engine.Status]string{
			engine.StatusQueued: "في الانتظار", engine.StatusRunning: "يستقبل البيانات...",
			engine.StatusPaused: "متوقف مؤقتا", engine.StatusDone: "اكتمل التحميل", engine.StatusError: "فشل التحميل",
		}[status]
		sizeTxt := "غير معروف"
		if tot > 0 {
			sizeTxt = humanBytes(tot)
		}
		rate, eta := "-", "-"
		if status == engine.StatusRunning {
			rate = humanBytes(p.speed) + "/s"
			if p.speed > 0 && tot > done {
				eta = fmtETA((tot - done) / p.speed)
			}
		}
		yn := "لا"
		if resum {
			yn = "نعم"
		}
		row2 := func(k, v string) layout.FlexChild {
			return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, pu.lbl(12, pal.text, v, text.Start, 1)),
					layout.Rigid(pu.lbl(12, pal.muted, k, text.End, 1)))
			})
		}
		tabs := []string{"حالة التحميل", "محدد السرعة", "الخيارات عند الاكتمال"}
		tabRow := []layout.FlexChild{}
		for i, tl := range tabs {
			bg, fg := pal.cardHi, pal.text
			if i == p.tabIdx {
				bg, fg = pal.accent, pal.onAccent
			}
			if i > 0 {
				tabRow = append(tabRow, gap)
			}
			tabRow = append(tabRow, layout.Rigid(pu.smallBtn(&p.tabBtn[i], tl, bg, fg)))
		}
		if status == engine.StatusDone {
			// IDM's separate "download complete" window: size, address, saved path.
			savedAt := ""
			if info != nil {
				savedAt = filepath.Join(info.Dir, info.Filename)
			}
			kids = kids[:0]
			kids = append(kids,
				layout.Rigid(pu.lbl(15, pal.green, "تم التحميل", text.End, 1)),
				layout.Rigid(pu.lbl(12, pal.text, "حجم الملف: "+humanBytes(done), text.End, 1)), sp(8),
				lab("العنوان"),
				layout.Rigid(pu.lbl(11, pal.muted, url, text.End, 2)), sp(8),
				lab("تم حفظ الملف في"),
				layout.Rigid(pu.lbl(12, pal.text, savedAt, text.End, 3)), sp(14),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceStart}.Layout(gtx,
						btn(&p.openFile, "فتح", true), gap,
						btn(&p.openWith, "فتح بواسطة...", false), gap,
						btn(&p.open, "فتح المجلد", false), gap,
						btn(&p.closeB, "إغلاق", false))
				}), sp(12),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(pu.lbl(12, pal.text, "لا تعرض هذه النافذة ثانية", text.End, 1)),
						layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
						layout.Rigid(material.CheckBox(pu.Th, &p.skipDone, "").Layout))
				}),
			)
			break
		}
		kids = kids[:0]
		kids = append(kids,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceStart}.Layout(gtx, tabRow...)
			}), sp(8))
		switch p.tabIdx {
		case 1:
			kids = append(kids,
				layout.Rigid(pu.lbl(12, pal.muted, "الحد الأقصى لسرعة كل التحميلات (KB/s)، صفر = بلا حد", text.End, 2)), sp(4),
				layout.Rigid(edit(&p.limitEd, "0")), sp(6),
				layout.Rigid(pu.smallBtn(&p.limitApply, "تطبيق", pal.accent, pal.onAccent)),
				layout.Rigid(pu.lbl(12, pal.text, p.limitMsg, text.End, 2)))
		case 2:
			opts := []string{"لا شيء", "فتح المجلد", "فتح الملف"}
			kids = append(kids, layout.Rigid(pu.lbl(12, pal.muted, "عند اكتمال هذا التحميل:", text.End, 1)), sp(4))
			for i, ol := range opts {
				bg, fg := pal.cardHi, pal.text
				mark := "○ "
				if i == p.afterSel {
					bg, fg = pal.accent, pal.onAccent
					mark = "● "
				}
				kids = append(kids, layout.Rigid(pu.smallBtn(&p.afterBtn[i], mark+ol, bg, fg)), sp(4))
			}
			kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(pu.lbl(12, pal.text, "لا تعرض نافذة الاكتمال", text.End, 1)),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(material.CheckBox(pu.Th, &p.skipDone, "").Layout))
			}))
		default:
			kids = append(kids,
				layout.Rigid(pu.lbl(13, pal.text, name, text.End, 1)),
				layout.Rigid(pu.lbl(11, pal.muted, url, text.End, 2)), sp(4),
				row2("الحالة", stText),
				row2("حجم الملف", sizeTxt),
				row2("المحمّل", fmt.Sprintf("%s ( %d%% )", humanBytes(done), int(frac*100))),
				row2("معدل النقل", rate),
				row2("الوقت المتبقي", eta),
				row2("إمكانية الاستئناف", yn),
				sp(6), layout.Rigid(progressBar(pal, frac, false)))
		}
		if status == engine.StatusError && errMsg != "" {
			kids = append(kids, layout.Rigid(pu.lbl(11, pal.red, pu.friendlyErr(errMsg), text.End, 2)))
		}
		pauseLbl := "إيقاف"
		if status != engine.StatusRunning {
			pauseLbl = "استئناف"
		}
		detLbl := "إخفاء التفاصيل"
		if p.hideDet {
			detLbl = "إظهار التفاصيل"
		}
		kids = append(kids, sp(10), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceStart}.Layout(gtx,
				btn(&p.detBtn, detLbl, false), gap,
				btn(&p.pause, pauseLbl, false), gap,
				btn(&p.cancelRun, "إلغاء الأمر", false))
		}))
		if !p.hideDet {
			kids = append(kids, sp(8),
				layout.Rigid(pu.lbl(11, pal.muted, "نقاط البداية لكل اتصال وحالة تقدمه", text.End, 1)),
				layout.Rigid(segmentBar(pal, segs)), sp(6),
				layout.Rigid(pu.lbl(11, pal.muted, "رقم   المحمّل   معلومات", text.End, 1)))
			cell := func(i int) layout.Widget {
				sg := segs[i]
				inf := "يستقبل البيانات..."
				if sg.Done >= sg.End-sg.Start+1 {
					inf = "اكتمل"
				} else if status != engine.StatusRunning {
					inf = "متوقف"
				} else if sp := p.segSpeed[sg.Start]; sp > 0 {
					rem := sg.End - sg.Start + 1 - sg.Done
					inf = fmt.Sprintf("%s/ث   %s", humanBytes(sp), fmtETA(rem/sp))
				}
				return pu.lbl(11, pal.text, fmt.Sprintf("%d   %s   %s", i+1, humanBytes(sg.Done), inf), text.End, 1)
			}
			for i := 0; i < len(segs); i += 2 {
				i := i
				kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if i+1 >= len(segs) {
						return cell(i)(gtx)
					}
					return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
						layout.Flexed(1, cell(i)), layout.Flexed(1, cell(i+1)))
				}))
			}
			if len(segs) == 0 {
				kids = append(kids, layout.Rigid(pu.lbl(11, pal.text, "اتصال واحد", text.End, 1)))
			}
		}
	}
	// RTL: buttons and rows align to the right edge.
	gtx.Locale.Direction = system.RTL
	pad := unit.Dp(14)
	if stage == popReady {
		pad = unit.Dp(10)
		if p.u.Lang != "ar" {
			gtx.Locale.Direction = system.LTR
		}
	}
	paint.Fill(gtx.Ops, pal.card)
	return layout.UniformInset(pad).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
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

func fmtETA(sec int64) string {
	switch {
	case sec >= 3600:
		return fmt.Sprintf("%d س %d د", sec/3600, sec%3600/60)
	case sec >= 60:
		return fmt.Sprintf("%d د %d ث", sec/60, sec%60)
	}
	return fmt.Sprintf("%d ثانية", sec)
}

// segmentBar draws one block per connection: filled part = bytes received.
func segmentBar(pal palette, segs []engine.Segment) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		w := gtx.Constraints.Max.X
		h := gtx.Dp(14)
		paint.FillShape(gtx.Ops, pal.track, clip.Rect(image.Rectangle{Max: image.Pt(w, h)}).Op())
		n := len(segs)
		if n == 0 {
			return layout.Dimensions{Size: image.Pt(w, h)}
		}
		gap := gtx.Dp(2)
		bw := (w - gap*(n-1)) / n
		for i, sg := range segs {
			x := i * (bw + gap)
			l := sg.End - sg.Start + 1
			fw := 0
			if l > 0 {
				fw = int(int64(bw) * sg.Done / l)
			}
			if fw > bw {
				fw = bw
			}
			if fw > 0 {
				paint.FillShape(gtx.Ops, pal.accent, clip.Rect(image.Rect(x, 0, x+fw, h)).Op())
			}
		}
		return layout.Dimensions{Size: image.Pt(w, h)}
	}
}

func popupOpenWith(path string) {
	if runtime.GOOS == "windows" {
		_ = exec.Command("rundll32", "shell32.dll,OpenAs_RunDLL", path).Start()
		return
	}
	popupOpenFile(path)
}

// segSample is one per-connection progress reading for speed sampling.
type segSample struct {
	done int64
	t    time.Time
}
