// Package ui implements Munazzil's Arabic-first interface.
// Visual identity: Sudan Net team, navy and gold, Cairo font.
package ui

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/font/opentype"
	"gioui.org/io/clipboard"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/system"
	"gioui.org/io/transfer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"gioui.org/x/component"

	"io"

	"munazzil/engine"
)

//go:embed assets/cairo.ttf
var cairoTTF []byte

// palette is one color scheme. Light is the default (per the owner's
// request); dark is optional from the settings panel and persisted.
type palette struct {
	bg, card, cardHi, text, muted, track, sep color.NRGBA
	accent, onAccent                          color.NRGBA
	green, red, sky                           color.NRGBA
}

var palLight = palette{
	bg:       color.NRGBA{0xF0, 0xF1, 0xF3, 0xFF},
	card:     color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF},
	cardHi:   color.NRGBA{0xE9, 0xED, 0xF4, 0xFF},
	text:     color.NRGBA{0x1A, 0x22, 0x33, 0xFF},
	muted:    color.NRGBA{0x5B, 0x6B, 0x7C, 0xFF},
	track:    color.NRGBA{0xDC, 0xE1, 0xE9, 0xFF},
	sep:      color.NRGBA{0xC3, 0xCB, 0xD7, 0xFF},
	accent:   color.NRGBA{0xD9, 0xA6, 0x2E, 0xFF},
	onAccent: color.NRGBA{0x0B, 0x1F, 0x3A, 0xFF},
	green:    color.NRGBA{0x1B, 0x9E, 0x67, 0xFF},
	red:      color.NRGBA{0xD4, 0x3D, 0x42, 0xFF},
	sky:      color.NRGBA{0x0B, 0x7F, 0xC2, 0xFF},
}

var palDark = palette{
	bg:       color.NRGBA{0x0B, 0x1F, 0x3A, 0xFF},
	card:     color.NRGBA{0x12, 0x2A, 0x4D, 0xFF},
	cardHi:   color.NRGBA{0x1A, 0x35, 0x5E, 0xFF},
	text:     color.NRGBA{0xF5, 0xF1, 0xE6, 0xFF},
	muted:    color.NRGBA{0x9F, 0xB3, 0xC8, 0xFF},
	track:    color.NRGBA{0x1E, 0x3A, 0x5F, 0xFF},
	sep:      color.NRGBA{0x2E, 0x4A, 0x74, 0xFF},
	accent:   color.NRGBA{0xE3, 0xB2, 0x3C, 0xFF},
	onAccent: color.NRGBA{0x0B, 0x1F, 0x3A, 0xFF},
	green:    color.NRGBA{0x34, 0xD3, 0x99, 0xFF},
	red:      color.NRGBA{0xE5, 0x48, 0x4D, 0xFF},
	sky:      color.NRGBA{0x19, 0xC2, 0xFF, 0xFF},
}

var tr = map[string]map[string]string{
	"ar": {
		"appTitle":           "منزّل",
		"subtitle":           "نسخة تجريبية · فريق سودان نت",
		"addHint":            "ألصق رابط التحميل هنا…",
		"paste":              "لصق",
		"batch":              "إضافة جماعية",
		"batchTitle":         "إضافة روابط دفعة واحدة",
		"batchHint":          "ألصق الروابط هنا — كل رابط في سطر…",
		"fromClip":           "من الحافظة",
		"addAll":             "إضافة الكل",
		"cancel":             "إلغاء",
		"clearDone":          "حذف المكتملة",
		"redownload":         "إعادة",
		"searchHint":         "بحث بالاسم… (Ctrl+F)",
		"speedLimit":         "محدد السرعة (KB/s)",
		"speedHint":          "0 = بلا حد",
		"apply":              "تطبيق",
		"about":              "حول البرنامج",
		"team":               "فريق سودان نت",
		"aboutText":          "منزّل — نسخة تجريبية v0.10 · الحقوق:",
		"visit":              "زيارة الموقع",
		"noResults":          "لا نتائج مطابقة",
		"categories":         "الفئات",
		"catAll":             "كل التحميلات",
		"catDone":            "المكتملة",
		"catPending":         "غير المكتملة",
		"cat_archives":       "مضغوطة",
		"cat_documents":      "مستندات",
		"cat_music":          "موسيقى",
		"cat_programs":       "برامج",
		"cat_video":          "فيديو",
		"cat_other":          "أخرى",
		"queues":             "الطوابير",
		"queueLabel":         "الطابور:",
		"newQueueBtn":        "إنشاء",
		"queueNameHint":      "اسم الطابور الجديد",
		"catDirs":            "مجلد لكل فئة",
		"catDirsHint":        "التنزيلات الجديدة فقط — الحالية تبقى مكانها",
		"queueMode":          "أضف للطابور دون بدء",
		"startQueue":         "بدء الطابور",
		"stopQueue":          "إيقاف الطابور",
		"schedFrom":          "من",
		"schedTo":            "إلى",
		"schedApply":         "تطبيق الجدولة",
		"schedDaily":         "التكرار يومياً بتوقيت الجهاز",
		"schedDailyBad":      "التكرار اليومي يتطلب وقت بدء",
		"schedDailyNext":     "جدولة يومية بتوقيت الجهاز",
		"queueConcurrent":    "ملفات معاً (1-8)",
		"queueRetries":       "إعادات (0-99)",
		"queueSave":          "حفظ الحدود",
		"queueLimitsHint":    "0 = إعادة بلا حد · انتظار 30 ثانية لكل ملف فاشل",
		"queueLimitsBad":     "التزامن من 1 إلى 8 والإعادات من 0 إلى 99",
		"queueLimitsSaved":   "حُفظت الحدود لهذا الطابور",
		"queueLimitsSummary": "الحدود المحفوظة: %d ملفات معاً · %d إعادات (0 بلا حد)",
		"schedBad":           "صيغة الوقت: 14:30",
		"clockHint":          "14:30",
		"schedStarts":        "يبدأ",
		"schedStops":         "يتوقف",
		"schedSep":           " · ",
		"queueEmpty":         "الطابور فارغ",
		"addBtn":             "تنزيل",
		"adding":             "جارٍ فحص الرابط…",
		"infoTitle":          "معلومات ملف التحميل",
		"infoProbing":        "جارٍ قراءة بيانات الملف من المصدر…",
		"infoName":           "اسم الملف",
		"infoSize":           "الحجم",
		"infoSizeUnknown":    "حجم غير معروف",
		"infoSaveTo":         "الحفظ في",
		"infoSaveHint":       "اكتب مسار أي مجلد أو قرص عندك",
		"infoStartBtn":       "بدء التحميل",
		"infoLaterBtn":       "التحميل لاحقاً",
		"pauseAll":           "إيقاف الكل",
		"resumeAll":          "استئناف الكل",
		"pause":              "إيقاف",
		"resume":             "استئناف",
		"remove":             "إزالة",
		"openDir":            "المجلد",
		"stRunning":          "يُحمّل الآن",
		"stPaused":           "متوقف مؤقتاً",
		"stDone":             "مكتمل",
		"stError":            "خطأ",
		"errNetwork":         "تعذّر الاتصال بالخادم. تحقّق من الشبكة وحاول مرة ثانية.",
		"errNotFound":        "الملف غير موجود على الخادم (404). تحقّق من الرابط.",
		"errForbidden":       "الخادم رفض الوصول إلى الملف (403).",
		"errDisk":            "لا توجد مساحة كافية على القرص.",
		"errGeneric":         "حدث خطأ أثناء التنزيل. حاول مرة ثانية.",
		"stQueued":           "في الانتظار",
		"remaining":          "متبقٍ",
		"unknown":            "حجم غير معروف",
		"empty":              "ألصق رابطاً في الأعلى لبدء أول تنزيل\nتقسيم متوازٍ واستكمال بعد الانقطاع",
		"footer":             "فريق سودان نت · © 2026 · مجاني ومفتوح المصدر · بلا إعلانات ولا تتبع",
		"lang":               "English",
		"settings":           "الإعدادات",
		"darkMode":           "الوضع الداكن",
		"menuTasks":          "المهام",
		"menuDl":             "التحميل",
		"menuView":           "عرض",
		"menuHelp":           "تعليمات",
		"mAddLink":           "إضافة رابط جديد",
		"mAddBatch":          "إضافة روابط متعددة",
		"mAddClip":           "إضافة من الحافظة",
		"mExit":              "خروج",
		"mHideCats":          "إخفاء الفئات",
		"mShowCats":          "إظهار الفئات",
		"addLinkTitle":       "إدخال رابط جديد للتحميل",
		"colFile":            "الملف",
		"colStatus":          "الحالة",
		"colSize":            "الحجم",
		"colProgress":        "التقدم",
		"colSpeed":           "السرعة",
		"cut":                "قص",
		"copy":               "نسخ",
		"selAll":             "تحديد الكل",
		"pasteEmpty":         "الحافظة فارغة أو لا تحوي نصاً",
		"clipNoURL":          "الحافظة لا تحوي رابط تحميل",
		"ok":                 "موافق",
		"closeCats":          "إغلاق",
		"mSchedRow":          "صف الجدولة",
	},
	"en": {
		"appTitle":           "Munazzil",
		"subtitle":           "Trial build · Sudan Net Team",
		"addHint":            "Paste a download link here…",
		"paste":              "Paste",
		"batch":              "Batch add",
		"batchTitle":         "Add multiple links",
		"batchHint":          "Paste links here — one per line…",
		"fromClip":           "From clipboard",
		"addAll":             "Add all",
		"cancel":             "Cancel",
		"clearDone":          "Clear done",
		"redownload":         "Retry",
		"searchHint":         "Search by name… (Ctrl+F)",
		"speedLimit":         "Speed limit (KB/s)",
		"speedHint":          "0 = unlimited",
		"apply":              "Apply",
		"about":              "About",
		"team":               "Sudan Net Team",
		"aboutText":          "Munazzil — trial build v0.10 · Rights:",
		"visit":              "Visit site",
		"noResults":          "No matching downloads",
		"categories":         "Categories",
		"catAll":             "All downloads",
		"catDone":            "Completed",
		"catPending":         "Incomplete",
		"cat_archives":       "Archives",
		"cat_documents":      "Documents",
		"cat_music":          "Music",
		"cat_programs":       "Programs",
		"cat_video":          "Video",
		"cat_other":          "Other",
		"queues":             "Queues",
		"queueLabel":         "Queue:",
		"newQueueBtn":        "Create",
		"queueNameHint":      "New queue name",
		"catDirs":            "Folder per category",
		"catDirsHint":        "New downloads only - existing ones stay put",
		"queueMode":          "Queue without starting",
		"startQueue":         "Start queue",
		"stopQueue":          "Stop queue",
		"schedFrom":          "From",
		"schedTo":            "To",
		"schedApply":         "Apply schedule",
		"schedDaily":         "Repeat daily in this computer's timezone",
		"schedDailyBad":      "Daily repetition needs a start time",
		"schedDailyNext":     "Daily schedule in this computer's timezone",
		"queueConcurrent":    "Files at once (1-8)",
		"queueRetries":       "Retries (0-99)",
		"queueSave":          "Save limits",
		"queueLimitsHint":    "0 = unlimited retries · 30 seconds per failed file",
		"queueLimitsBad":     "Concurrent files: 1 to 8; retries: 0 to 99",
		"queueLimitsSaved":   "Limits saved for this queue",
		"queueLimitsSummary": "Saved limits: %d files at once · %d retries (0 unlimited)",
		"schedBad":           "Time format: 14:30",
		"clockHint":          "14:30",
		"schedStarts":        "starts",
		"schedStops":         "stops",
		"schedSep":           " · ",
		"queueEmpty":         "Queue empty",
		"addBtn":             "Download",
		"adding":             "Checking the link…",
		"infoTitle":          "Download file info",
		"infoProbing":        "Reading file info from the source…",
		"infoName":           "File name",
		"infoSize":           "Size",
		"infoSizeUnknown":    "Unknown size",
		"infoSaveTo":         "Save to",
		"infoSaveHint":       "Type any folder or drive path",
		"infoStartBtn":       "Start download",
		"infoLaterBtn":       "Download later",
		"pauseAll":           "Pause all",
		"resumeAll":          "Resume all",
		"pause":              "Pause",
		"resume":             "Resume",
		"remove":             "Remove",
		"openDir":            "Folder",
		"stRunning":          "Downloading",
		"stPaused":           "Paused",
		"stDone":             "Done",
		"stError":            "Error",
		"errNetwork":         "Could not reach the server. Check your connection and try again.",
		"errNotFound":        "File not found on the server (404). Check the link.",
		"errForbidden":       "The server refused access to the file (403).",
		"errDisk":            "Not enough disk space.",
		"errGeneric":         "Something went wrong while downloading. Try again.",
		"stQueued":           "Queued",
		"remaining":          "left",
		"unknown":            "unknown size",
		"empty":              "Paste a link above to start your first download\nParallel segments and resume after interruption",
		"footer":             "Sudan Net Team · © 2026 · Free and open source · No ads, no tracking",
		"lang":               "عربي",
		"settings":           "Settings",
		"darkMode":           "Dark mode",
		"menuTasks":          "Tasks",
		"menuDl":             "Downloads",
		"menuView":           "View",
		"menuHelp":           "Help",
		"mAddLink":           "Add new link",
		"mAddBatch":          "Add multiple links",
		"mAddClip":           "Add from clipboard",
		"mExit":              "Exit",
		"mHideCats":          "Hide categories",
		"mShowCats":          "Show categories",
		"addLinkTitle":       "Enter a new download address",
		"colFile":            "File",
		"colStatus":          "Status",
		"colSize":            "Size",
		"colProgress":        "Progress",
		"colSpeed":           "Speed",
		"cut":                "Cut",
		"copy":               "Copy",
		"selAll":             "Select all",
		"pasteEmpty":         "Clipboard is empty or holds no text",
		"clipNoURL":          "Clipboard holds no download link",
		"ok":                 "OK",
		"closeCats":          "Close",
		"mSchedRow":          "Schedule row",
	},
}

// UI holds all widget state for the main window.
type UI struct {
	links         linkListUI
	batchImported bool

	Th   *material.Theme
	Lang string
	Dark bool

	urlEd         widget.Editor
	addBtn        widget.Clickable
	langBtn       widget.Clickable
	pauseAll      widget.Clickable
	resumeAll     widget.Clickable
	settingsBtn   widget.Clickable
	darkSwitch    widget.Bool
	catDirsSwitch widget.Bool
	settingsOpen  bool
	aboutOpen     bool
	aboutClose    widget.Clickable
	aboutVisit    widget.Clickable
	aboutTag      struct{ identity byte }
	pal           palette
	settingsFile  string
	list          layout.List
	rows          map[string]*rowBtns

	// Top text menu bar (hover opens, like classic desktop managers).
	openMenu    int // -1 = none open
	titleClicks [4]widget.Clickable
	titleTags   [4]struct{ identity byte }
	scrimTag    struct{ identity byte }
	menuBtns    [4][7]widget.Clickable

	// Toolbar: the first button adds a link; the rest act on the
	// selected table row (selection model like the reference UI).
	tbAdd      widget.Clickable
	tbResume   widget.Clickable
	tbPause    widget.Clickable
	tbRemove   widget.Clickable
	tbRedl     widget.Clickable
	tbFolder   widget.Clickable
	checksum   checksumUI
	selectedID string
	lastSnap   []engine.Info

	// Collapsible category sidebar (X button + عرض menu toggle).
	catsHidden bool
	closeCats  widget.Clickable

	// Schedule/queue row: hidden by default so the table stays primary;
	// toggled from the التحميل menu (checkmark).
	schedVisible bool

	// Add-link dialog: focused field, clipboard prefill, right-click
	// context menu at the cursor, explicit clipboard-error feedback.
	addDlgOpen bool
	addCancel  widget.Clickable
	fieldCtx   component.ContextArea
	ctxPaste   widget.Clickable
	ctxCut     widget.Clickable
	ctxCopy    widget.Clickable
	ctxAll     widget.Clickable
	ctxDel     widget.Clickable
	dlgTag     struct{}
	clipAction int
	clipMsg    string
	dlgAdded   bool

	// File-info dialog (معلومات ملف التحميل): the probe reads the real
	// name/size from the source, then the user picks the destination
	// folder before starting or queueing — the reference add flow.
	infoOpen     bool
	infoName     widget.Editor
	infoDir      widget.Editor
	infoBrowse   widget.Clickable
	infoDirStr   string
	infoDirFill  bool
	infoStart    widget.Clickable
	infoLater    widget.Clickable
	infoCancel   widget.Clickable
	infoMu       sync.Mutex
	infoProbing  bool
	infoBusy     bool
	infoURL      string
	infoSize     int64
	infoErr      string
	infoNameStr  string
	infoNeedFill bool
	infoAdded    bool

	// Anchors recorded by menuBar for the menuOverlay layer.
	menuXPos   int
	menuBarH   int
	menuDDW    int
	menuWidths [4]int

	// OnExit is wired by main to close the window (خروج menu item).
	OnExit func()

	searchEd widget.Editor
	search   string

	catFilter string
	catBtns   map[string]*widget.Clickable

	batchOpen    bool
	batchEd      widget.Editor
	batchBtn     widget.Clickable
	batchGo      widget.Clickable
	batchClip    widget.Clickable
	batchCancel  widget.Clickable
	batchDir     widget.Editor
	batchBrowse  widget.Clickable
	batchDirStr  string
	batchDirFill bool
	clearDone    widget.Clickable

	limitEd    widget.Editor
	limitApply widget.Clickable
	LimitKBs   int

	linkBtn  widget.Clickable
	visitBtn widget.Clickable
	rootTag  struct{}

	queueMode       widget.Bool
	startQueue      widget.Clickable
	stopQueue       widget.Clickable
	startEd         widget.Editor
	stopEd          widget.Editor
	schedBtn        widget.Clickable
	schedErr        string
	schedDaily      widget.Bool
	concurrentEd    widget.Editor
	retriesEd       widget.Editor
	limitsSave      widget.Clickable
	concurrentMinus widget.Clickable
	concurrentPlus  widget.Clickable
	retriesMinus    widget.Clickable
	retriesPlus     widget.Clickable
	limitsQueue     string
	limitsMsg       string
	limitsBad       bool
	activeQueue     string
	newQueueEd      widget.Editor
	newQueueBtn     widget.Clickable
	queueClicks     map[string]*widget.Clickable
	queuesFake      []engine.QueueInfo // screenshot harness only
	queueRunning    bool
	queueCount      int

	addMu  sync.Mutex
	adding bool
	addErr string

	mgr *engine.Manager
	inv func()
}

type rowBtns struct {
	sel widget.Clickable
}

// Clipboard routing actions for the dialog's own tag (see handleClip).
const (
	clipNone = iota
	clipPrefill
	clipPaste
	clipAddFromClip
	clipBatchPaste
)

// New builds the UI with the embedded Cairo font.
func New(mgr *engine.Manager) (*UI, error) { return NewWithFont(cairoTTF, mgr) }

// NewWithFont builds the UI with an explicit font (testing).
func NewWithFont(fontTTF []byte, mgr *engine.Manager) (*UI, error) {
	face, err := opentype.Parse(fontTTF)
	if err != nil {
		return nil, err
	}
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection([]font.FontFace{
		{Font: font.Font{Typeface: "Cairo"}, Face: face},
	}))
	u := &UI{
		Th:   th,
		Lang: "ar",
		pal:  palLight,
		rows: map[string]*rowBtns{},
		list: layout.List{Axis: layout.Vertical},
		mgr:  mgr,
	}
	u.activeQueue = "main"
	u.openMenu = -1
	u.queueClicks = map[string]*widget.Clickable{}
	u.newQueueEd.SingleLine = true
	if mgr != nil {
		u.catDirsSwitch.Value = mgr.CategoryDirs()
	}
	u.urlEd.SingleLine = true
	u.startEd.SingleLine = true
	u.stopEd.SingleLine = true
	u.concurrentEd.SingleLine = true
	u.retriesEd.SingleLine = true
	return u, nil
}

// SetInvalidate registers a callback used to refresh the window after
// background events (e.g. a finished probe).
func (u *UI) SetInvalidate(f func()) { u.inv = f }

// SetURLForTest prefills the URL field (screenshot harness only).
func (u *UI) SetURLForTest(s string) { u.urlEd.SetText(s) }

// SetDarkForTest forces a palette (screenshot harness only).
func (u *UI) SetDarkForTest(dark bool) {
	u.Dark = dark
	u.darkSwitch.Value = dark
	if dark {
		u.pal = palDark
	} else {
		u.pal = palLight
	}
}

// OpenSettingsForTest opens the settings panel (screenshot harness only).
func (u *UI) OpenSettingsForTest() { u.settingsOpen = true }

// OpenInfoDialogForTest opens the file-info dialog with the given
// synthetic values (no network in the harness); the caller must label
// them synthetic in any shared render.
func (u *UI) OpenInfoDialogForTest(url, name, dir string, size int64) {
	u.infoOpen = true
	u.infoURL = url
	u.infoSize = size
	u.infoName.SetText(name)
	u.infoDir.SetText(dir)
}

// OpenAddDialogForTest opens the add-link dialog for visual harnesses.
func (u *UI) OpenAddDialogForTest() { u.addDlgOpen = true }

// OpenMenuForTest opens one of the top menus (0..3) for visual harnesses.
func (u *UI) OpenMenuForTest(i int) { u.openMenu = i }

// SelectRowForTest selects a download row for visual harnesses.
func (u *UI) SelectRowForTest(id string) { u.selectedID = id }

// SetCatsHiddenForTest hides the category sidebar for visual harnesses.
func (u *UI) SetCatsHiddenForTest(h bool) { u.catsHidden = h }

// SetSchedVisibleForTest shows the schedule row in the harness.
func (u *UI) SetSchedVisibleForTest(v bool) { u.schedVisible = v }

// OpenBatchForTest opens the batch-add dialog (screenshot harness).
func (u *UI) OpenBatchForTest() { u.batchOpen = true }

// SetSearchForTest seeds the search box (screenshot harness).
func (u *UI) SetSearchForTest(s string) { u.searchEd.SetText(s) }

// SetCategoryForTest selects a sidebar category (screenshot harness).
func (u *UI) SetCategoryForTest(c string) { u.catFilter = c }

// SudanNetURL is the team's home, opened by the clickable credit.
const SudanNetURL = "https://almoatn.yoo7.com"

// LoadSettings reads saved preferences (theme + speed limit) from the
// config dir. The pre-v0.7 theme.json is still honored.
func (u *UI) LoadSettings(dir string) {
	u.settingsFile = filepath.Join(dir, "settings.json")
	type settings struct {
		Dark     bool  `json:"dark"`
		LimitKBs int64 `json:"limit_kbs"`
	}
	var v settings
	b, err := os.ReadFile(u.settingsFile)
	if err == nil && json.Unmarshal(b, &v) == nil {
		if v.Dark {
			u.SetDarkForTest(true)
		}
		u.LimitKBs = int(v.LimitKBs)
	} else if b, err := os.ReadFile(filepath.Join(dir, "theme.json")); err == nil {
		var old struct {
			Dark bool `json:"dark"`
		}
		if json.Unmarshal(b, &old) == nil && old.Dark {
			u.SetDarkForTest(true)
		}
	}
	if u.LimitKBs > 0 {
		u.limitEd.SetText(strconv.Itoa(u.LimitKBs))
	}
}

// saveSettings persists the current choices; best effort.
func (u *UI) saveSettings() {
	if u.settingsFile == "" {
		return
	}
	b, _ := json.Marshal(struct {
		Dark     bool `json:"dark"`
		LimitKBs int  `json:"limit_kbs"`
	}{u.Dark, u.LimitKBs})
	_ = os.WriteFile(u.settingsFile, b, 0o644)
}

// ApplyRateLimit parses the settings field and applies it to the engine.
func (u *UI) ApplyRateLimit() {
	n, err := strconv.Atoi(strings.TrimSpace(u.limitEd.Text()))
	if err != nil || n < 0 {
		n = 0
		u.limitEd.SetText("0")
	}
	u.LimitKBs = n
	if u.mgr != nil {
		u.mgr.Limiter.SetRate(int64(n) * 1024)
	}
	u.saveSettings()
}

// openURL opens a web page in the system browser, best effort.
func openURL(link string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", link)
	case "darwin":
		cmd = exec.Command("open", link)
	default:
		cmd = exec.Command("xdg-open", link)
	}
	_ = cmd.Start()
}

// TrackSpeeds updates smoothed per-download speeds between frames.
func TrackSpeeds(prev, speeds map[string]int64, snap []engine.Info, dt float64) {
	if dt <= 0.01 {
		return
	}
	for _, in := range snap {
		s := int64(float64(in.Done-prev[in.ID]) / dt)
		if s < 0 || in.Status != engine.StatusRunning {
			s = 0
		}
		speeds[in.ID] = (speeds[in.ID] + s) / 2
		prev[in.ID] = in.Done
	}
}

// Layout renders the whole window from a snapshot.
func (u *UI) Layout(gtx layout.Context, snap []engine.Info, speeds map[string]int64) layout.Dimensions {
	rtl := u.Lang == "ar"
	paint.Fill(gtx.Ops, u.pal.bg)

	// Ctrl+F focuses the search box, matching the desktop managers this
	// program takes its ideas from. Best effort: needs verification on
	// real Windows (browser-only verification is not possible headless).
	for {
		ev, ok := gtx.Source.Event(key.Filter{Optional: key.ModCtrl, Name: "F"})
		if !ok {
			break
		}
		if _, ok := ev.(key.Event); ok {
			gtx.Execute(key.FocusCmd{Tag: &u.searchEd})
		}
	}
	event.Op(gtx.Ops, &u.rootTag)

	u.lastSnap = snap
	u.readClipboard(gtx)

	filtered := u.filterSnapshot(snap)
	body := layout.Flexed(1, u.listArea(rtl, filtered, speeds))
	if !u.catsHidden && gtx.Constraints.Max.X >= gtx.Dp(820) {
		body = layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Rigid(u.sidebar(rtl, snap)),
				layout.Flexed(1, u.listArea(rtl, filtered, speeds)),
			)
		})
	}
	content := func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(u.menuBar(rtl)),
			layout.Rigid(u.toolbar(rtl)),
			layout.Rigid(u.settingsPanel(rtl)),
			layout.Rigid(u.queueRow(rtl)),
			body,
			layout.Rigid(u.footer),
		)
	}
	// Evaluate menu visibility after content processes this frame's input.
	// An early return based on last frame's openMenu loses the first hover.
	layers := []layout.StackChild{layout.Stacked(content), layout.Stacked(u.menuOverlay(rtl))}
	if u.batchOpen {
		layers = append(layers, layout.Expanded(u.batchOverlay(rtl)))
	}
	if u.addDlgOpen {
		layers = append(layers, layout.Expanded(u.addDialog(rtl)))
	}
	if u.infoOpen {
		layers = append(layers, layout.Expanded(u.infoDialog(rtl)))
	}
	if u.links.open {
		layers = append(layers, layout.Expanded(u.linkListDialog()))
	}
	if u.checksum.open {
		layers = append(layers, layout.Expanded(u.checksumDialog()))
	}
	if u.aboutOpen {
		layers = append(layers, layout.Stacked(u.aboutDialog()))
	}
	return layout.Stack{}.Layout(gtx, layers...)
}

// aboutDialog is a separate modal, not a shortcut to Settings.
func (u *UI) aboutDialog() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if u.aboutClose.Clicked(gtx) {
			u.aboutOpen = false
			gtx.Execute(op.InvalidateCmd{})
		}
		if u.aboutVisit.Clicked(gtx) {
			openURL(SudanNetURL)
		}
		for {
			ev, ok := gtx.Event(key.Filter{Name: key.NameEscape})
			if !ok {
				break
			}
			if e, ok := ev.(key.Event); ok && e.State == key.Press {
				u.aboutOpen = false
			}
		}
		for {
			_, ok := gtx.Event(pointer.Filter{Target: &u.aboutTag, Kinds: pointer.Press | pointer.Release | pointer.Move | pointer.Scroll})
			if !ok {
				break
			}
		}
		if !u.aboutOpen {
			return layout.Dimensions{}
		}
		return layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
				event.Op(gtx.Ops, &u.aboutTag)
				paint.Fill(gtx.Ops, color.NRGBA{A: 100})
				return layout.Dimensions{Size: gtx.Constraints.Max}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = gtx.Constraints.Max
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					w := min(gtx.Dp(420), gtx.Constraints.Max.X-gtx.Dp(32))
					gtx.Constraints.Min.X = w
					gtx.Constraints.Max.X = w
					return fillRounded(gtx, 6, u.pal.sep, func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(unit.Dp(1)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return fillRounded(gtx, 5, u.pal.card, func(gtx layout.Context) layout.Dimensions {
								return layout.UniformInset(unit.Dp(18)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									name, desc, version, license, close, site := "منزّل Munazzil", "مدير تنزيل مستقل من فريق سودان نت", "نسخة تجريبية v0.12", "مجاني ومفتوح المصدر - ترخيص MIT", "إغلاق", "زيارة سودان نت"
									if u.Lang != "ar" {
										name = "Munazzil"
										desc = "Independent download manager by Sudan Net"
										version = "Trial build v0.12"
										license = "Free and open source - MIT license"
										close = "Close"
										site = "Visit Sudan Net"
									}
									gap := func() layout.FlexChild { return layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout) }
									return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
										layout.Rigid(u.lbl(13, u.pal.muted, u.t("about"), u.align(), 1)), gap(),
										layout.Rigid(u.lbl(22, u.pal.text, name, text.Middle, 1)),
										layout.Rigid(u.lbl(12, u.pal.muted, version, text.Middle, 1)), gap(),
										layout.Rigid(u.lbl(13, u.pal.text, desc, u.align(), 2)),
										layout.Rigid(u.lbl(12, u.pal.muted, license, u.align(), 2)), gap(),
										layout.Rigid(u.smallBtn(&u.aboutVisit, site, u.pal.cardHi, u.pal.sky)),
										layout.Rigid(u.lbl(11, u.pal.muted, SudanNetURL, text.Start, 1)), gap(),
										layout.Rigid(u.smallBtn(&u.aboutClose, close, u.pal.accent, u.pal.onAccent)),
									)
								})
							})
						})
					})
				})
			}),
		)
	}
}

// readClipboard routes clipboard read responses that were requested with
// the dialog's own tag. Routing through our tag (not the editor's) lets us
// prefill the add dialog, report an empty or unreadable clipboard instead
// of failing silently, and add links straight from the clipboard.
func (u *UI) readClipboard(gtx layout.Context) {
	for {
		ev, ok := gtx.Source.Event(transfer.TargetFilter{Target: &u.dlgTag, Type: "application/text"})
		if !ok {
			break
		}
		de, ok := ev.(transfer.DataEvent)
		if !ok {
			continue
		}
		content, err := io.ReadAll(de.Open())
		if err != nil {
			content = nil
		}
		u.handleClip(strings.TrimSpace(string(content)))
	}
}

func (u *UI) handleClip(s string) {
	switch u.clipAction {
	case clipPrefill:
		if url := firstURL(s); url != "" {
			u.urlEd.SetText(url)
		}
	case clipPaste:
		if s == "" {
			u.clipMsg = u.t("pasteEmpty")
		} else {
			u.clipMsg = ""
			u.urlEd.Insert(s)
		}
	case clipAddFromClip:
		if url := firstURL(s); url != "" {
			u.clipMsg = ""
			// Same flow as the add dialog: probe first, then the
			// file-info dialog with the folder choice - no silent
			// immediate start on paste.
			u.startProbe(url)
		} else {
			u.clipMsg = u.t("clipNoURL")
		}
	case clipBatchPaste:
		if s != "" {
			u.batchEd.Insert(s + "\n")
		}
	}
	u.clipAction = clipNone
}

// firstURL returns the first http(s) token in s, or "".
func firstURL(s string) string {
	for _, tok := range strings.Fields(s) {
		if strings.HasPrefix(tok, "http://") || strings.HasPrefix(tok, "https://") {
			return tok
		}
	}
	return ""
}

// filterSnapshot applies the category sidebar and the search box.
func (u *UI) filterSnapshot(snap []engine.Info) []engine.Info {
	q := strings.ToLower(strings.TrimSpace(u.searchEd.Text()))
	var out []engine.Info
	for _, in := range snap {
		switch u.catFilter {
		case "":
		case "done":
			if in.Status != engine.StatusDone {
				continue
			}
		case "pending":
			if in.Status == engine.StatusDone {
				continue
			}
		default:
			if string(engine.Categorize(in.Filename)) != u.catFilter {
				continue
			}
		}
		if q != "" && !strings.Contains(strings.ToLower(in.Filename), q) {
			continue
		}
		out = append(out, in)
	}
	return out
}

var catDefs = []struct{ id, key string }{
	{"", "catAll"},
	{"done", "catDone"},
	{"pending", "catPending"},
	{"archives", "cat_archives"},
	{"documents", "cat_documents"},
	{"music", "cat_music"},
	{"programs", "cat_programs"},
	{"video", "cat_video"},
	{"other", "cat_other"},
}

// sidebar is the category panel, shown when the window is wide enough.
func (u *UI) sidebar(rtl bool, snap []engine.Info) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if u.catBtns == nil {
			u.catBtns = map[string]*widget.Clickable{}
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
		if u.closeCats.Clicked(gtx) {
			u.catsHidden = true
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
		for _, d := range catDefs {
			d := d
			btn := u.catBtns[d.id]
			if btn == nil {
				btn = &widget.Clickable{}
				u.catBtns[d.id] = btn
			}
			if btn.Clicked(gtx) {
				u.catFilter = d.id
			}
			items = append(items, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				selected := u.catFilter == d.id
				return material.Clickable(gtx, btn, func(gtx layout.Context) layout.Dimensions {
					bg := u.pal.card
					if selected {
						bg = u.pal.cardHi
					}
					return fillRounded(gtx, 6, bg, func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(gtx,
							func(gtx layout.Context) layout.Dimensions {
								lc := u.pal.text
								if selected {
									lc = u.pal.accent
								}
								lbl := layout.Rigid(u.lbl(12, lc, u.t(d.key), u.align(), 1))
								gap := layout.Flexed(1, layout.Spacer{}.Layout)
								cnt := layout.Rigid(u.lbl(11, u.pal.muted, fmt.Sprintf("%d", counts[d.id]), text.End, 1))
								kids := []layout.FlexChild{lbl, gap, cnt}
								if rtl {
									kids = reversed(kids)
								}
								return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
							})
					})
				})
			}))
		}
		gtx.Constraints.Min.X = gtx.Dp(150)
		gtx.Constraints.Max.X = gtx.Dp(190)
		return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(6), Left: unit.Dp(10), Right: unit.Dp(4)}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				return fillRounded(gtx, 10, u.pal.card, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(2), Left: unit.Dp(4), Right: unit.Dp(4)}.Layout(gtx,
						func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx, items...)
						})
				})
			})
	}
}

// searchBar is the Ctrl+F-reachable name filter under the add bar.
// batchOverlay is the multi-link dialog («إضافة جماعية»).
func (u *UI) batchOverlay(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if u.batchCancel.Clicked(gtx) {
			u.batchOpen = false
		}
		if u.batchClip.Clicked(gtx) {
			// Focus first: the editor's own shortcut/clipboard filters only
			// see events while it is focused.
			gtx.Execute(key.FocusCmd{Tag: &u.batchEd})
			u.clipAction = clipBatchPaste
			gtx.Execute(clipboard.ReadCmd{Tag: &u.dlgTag})
		}
		if u.batchGo.Clicked(gtx) {
			u.startBatchAdd()
		}
		u.infoMu.Lock()
		if u.batchDirFill {
			u.batchDir.SetText(u.batchDirStr)
			u.batchDirFill = false
		}
		u.infoMu.Unlock()
		if u.batchBrowse.Clicked(gtx) {
			start := strings.TrimSpace(u.batchDir.Text())
			go func() {
				dir, err := pickFolder(start)
				if err != nil || dir == "" {
					return
				}
				u.infoMu.Lock()
				u.batchDirStr = dir
				u.batchDirFill = true
				u.infoMu.Unlock()
				if u.inv != nil {
					u.inv()
				}
			}()
		}
		return layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				defer clip.Rect(image.Rectangle{Max: gtx.Constraints.Max}).Push(gtx.Ops).Pop()
				paint.Fill(gtx.Ops, color.NRGBA{A: 110})
				return layout.Dimensions{Size: gtx.Constraints.Max}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				// Center positions within the child's own reported size, and
				// Stack clears Min for Stacked children, so restore the full
				// area as Min for real centering.
				gtx.Constraints.Min = gtx.Constraints.Max
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Dp(420)
					gtx.Constraints.Max.X = min(gtx.Constraints.Max.X-gtx.Dp(32), gtx.Dp(560))
					return fillRounded(gtx, 10, u.pal.card, func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(unit.Dp(14)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							edBox := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return fillRounded(gtx, 8, u.pal.bg, func(gtx layout.Context) layout.Dimensions {
									return layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										gtx.Constraints.Min.Y = gtx.Dp(150)
										e := material.Editor(u.Th, &u.batchEd, u.t("batchHint"))
										e.Color = u.pal.text
										e.HintColor = u.pal.muted
										e.TextSize = unit.Sp(13)
										return e.Layout(gtx)
									})
								})
							})
							kids := []layout.FlexChild{
								layout.Rigid(u.smallBtn(&u.batchGo, u.t("addAll"), u.pal.accent, u.pal.onAccent)),
								layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
								layout.Rigid(u.smallBtn(&u.batchClip, u.t("fromClip"), u.pal.cardHi, u.pal.text)),
								layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
								layout.Rigid(u.smallBtn(&u.batchCancel, u.t("cancel"), u.pal.cardHi, u.pal.text)),
							}
							if rtl {
								kids = reversed(kids)
							}
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(u.lbl(14, u.pal.text, u.t("batchTitle"), u.align(), 1)),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									if !u.batchImported {
										return layout.Dimensions{}
									}
									gtx.Constraints.Min.X = gtx.Constraints.Max.X
									return u.lbl(11, u.pal.muted, u.checkText("روابط مستوردة: إضافة الكل تجلب معلومات الملفات وتضيفها دون بدء. لن تُستعاد أجزاء تنزيل أو إعدادات.", "Imported links: Add all fetches file information and adds without starting. No partial downloads or settings are restored."), u.align(), 3)(gtx)
								}),
								layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
								edBox,
								layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
											return fillRounded(gtx, 8, u.pal.bg, func(gtx layout.Context) layout.Dimensions {
												return layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
													e := material.Editor(u.Th, &u.batchDir, u.t("infoSaveHint"))
													e.Color = u.pal.text
													e.HintColor = u.pal.muted
													e.TextSize = unit.Sp(12)
													return e.Layout(gtx)
												})
											})
										}),
										layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
										layout.Rigid(u.smallBtn(&u.batchBrowse, "…", u.pal.cardHi, u.pal.text)),
									)
								}),
								layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
								}),
							)
						})
					})
				})
			}),
		)
	}
}

// openAddDialog opens the add-link dialog: the field takes focus (so
// Ctrl+V works immediately) and a clipboard link prefills it, matching the
// reference add dialog.
func (u *UI) openAddDialog(gtx layout.Context) {
	u.addDlgOpen = true
	u.clipMsg = ""
	u.clipAction = clipPrefill
	gtx.Execute(key.FocusCmd{Tag: &u.urlEd})
	gtx.Execute(clipboard.ReadCmd{Tag: &u.dlgTag})
}

// addDialog is the modal «إدخال رابط جديد للتحميل» dialog: focused address
// field with a right-click context menu at the cursor, queue toggle, and
// تنزيل/إلغاء actions.
func (u *UI) addDialog(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if u.addCancel.Clicked(gtx) {
			u.addDlgOpen = false
		}
		u.addMu.Lock()
		adding, addErr := u.adding, u.addErr
		u.addMu.Unlock()
		if u.dlgAdded && !adding && addErr == "" {
			u.addDlgOpen = false
			u.dlgAdded = false
			u.urlEd.SetText("")
		}
		if u.addBtn.Clicked(gtx) {
			if u.queueMode.Value {
				// Queue-without-start skips the info dialog: nothing
				// starts, and the folder can be picked when it starts.
				u.startAdd(u.urlEd.Text())
				u.dlgAdded = true
			} else {
				u.addDlgOpen = false
				u.startProbe(u.urlEd.Text())
			}
		}
		// On Windows, use an actual OS popup, not the custom Gio menu.
		u.fieldCtx.Update(gtx)
		if u.fieldCtx.Activated() {
			gtx.Execute(key.FocusCmd{Tag: &u.urlEd})
			if cmd, native := nativeTextMenu(u.Lang == "ar", u.urlEd.SelectedText() != "", u.urlEd.Text() != ""); native {
				u.traceMenu(fmt.Sprintf("native popup result=%d", cmd))
				u.fieldCtx.Dismiss()
				u.runTextCommand(gtx, cmd)
			}
		}
		if u.ctxPaste.Clicked(gtx) {
			u.runTextCommand(gtx, textPaste)
		}
		if u.ctxCut.Clicked(gtx) {
			u.runTextCommand(gtx, textCut)
		}
		if u.ctxCopy.Clicked(gtx) {
			u.runTextCommand(gtx, textCopy)
		}
		if u.ctxAll.Clicked(gtx) {
			u.runTextCommand(gtx, textSelectAll)
		}
		if u.ctxDel.Clicked(gtx) {
			u.runTextCommand(gtx, textDelete)
		}

		btnLabel := u.t("addBtn")
		if adding {
			btnLabel = u.t("adding")
		}
		return layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				defer clip.Rect(image.Rectangle{Max: gtx.Constraints.Max}).Push(gtx.Ops).Pop()
				paint.Fill(gtx.Ops, color.NRGBA{A: 110})
				return layout.Dimensions{Size: gtx.Constraints.Max}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = gtx.Constraints.Max
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Dp(420)
					gtx.Constraints.Max.X = min(gtx.Constraints.Max.X-gtx.Dp(32), gtx.Dp(560))
					return fillRounded(gtx, 10, u.pal.card, func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(unit.Dp(14)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							field := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min.X = gtx.Constraints.Max.X
								var edDims layout.Dimensions
								return layout.Stack{}.Layout(gtx,
									layout.Stacked(func(gtx layout.Context) layout.Dimensions {
										edDims = fillRounded(gtx, 8, u.pal.bg, func(gtx layout.Context) layout.Dimensions {
											return layout.UniformInset(unit.Dp(10)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
												e := material.Editor(u.Th, &u.urlEd, u.t("addHint"))
												e.Color = u.pal.text
												e.HintColor = u.pal.muted
												e.TextSize = unit.Sp(14)
												return e.Layout(gtx)
											})
										})
										return edDims
									}),
									// ContextArea must be Stacked AFTER the
									// editor: layout.Stack always puts Expanded
									// children at the bottom, so as Expanded it
									// sat under the editor and never received
									// the right-click (real mouse-paste bug).
									// Its area must equal the editor's real
									// size, not Constraints.Max, or the stack
									// inflates and the menu position shifts.
									layout.Stacked(func(gtx layout.Context) layout.Dimensions {
										gtx.Constraints.Min = edDims.Size
										return u.fieldCtx.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
											return u.ctxMenu(gtx)
										})
									}),
								)
							})
							msg := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if u.clipMsg == "" {
									return layout.Dimensions{}
								}
								return layout.Inset{Top: unit.Dp(4)}.Layout(gtx, u.lbl(11, u.pal.red, u.clipMsg, u.align(), 2))
							})
							errL := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if addErr == "" {
									return layout.Dimensions{}
								}
								return layout.Inset{Top: unit.Dp(4)}.Layout(gtx, u.lbl(11, u.pal.red, addErr, u.align(), 2))
							})
							cb := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								c := material.CheckBox(u.Th, &u.queueMode, u.t("queueMode"))
								c.Color = u.pal.text
								c.IconColor = u.pal.text
								return c.Layout(gtx)
							})
							kids := []layout.FlexChild{
								layout.Rigid(u.smallBtn(&u.addBtn, btnLabel, u.pal.accent, u.pal.onAccent)),
								layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
								layout.Rigid(u.smallBtn(&u.addCancel, u.t("cancel"), u.pal.cardHi, u.pal.text)),
							}
							if rtl {
								kids = reversed(kids)
							}
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(u.lbl(14, u.pal.text, u.t("addLinkTitle"), u.align(), 1)),
								layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
								field,
								msg,
								errL,
								layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
								cb,
								layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
								}),
							)
						})
					})
				})
			}),
		)
	}
}

// startProbe opens the file-info dialog and probes the URL; the real
// name/size fill in when the source answers (unknown size stays unknown).
func (u *UI) startProbe(raw string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return
	}
	u.infoMu.Lock()
	u.infoOpen = true
	u.infoProbing = true
	u.infoBusy = false
	u.infoURL = raw
	u.infoSize = -1
	u.infoErr = ""
	u.infoAdded = false
	u.infoNeedFill = false
	u.infoMu.Unlock()
	u.infoName.SetText("")
	u.infoDir.SetText(u.mgr.DownloadDir())
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		res, err := u.mgr.ProbeURL(ctx, raw)
		u.infoMu.Lock()
		u.infoProbing = false
		if err != nil {
			u.infoErr = err.Error()
		} else {
			u.infoSize = res.Size
			u.infoNameStr = res.Filename
			u.infoNeedFill = true
		}
		u.infoMu.Unlock()
		if u.inv != nil {
			u.inv()
		}
	}()
}

// infoAdd registers the download with the folder and name the user chose
// in the file-info dialog; startNow=false leaves it queued (التحميل لاحقاً).
func (u *UI) infoAdd(startNow bool) {
	u.infoMu.Lock()
	raw := u.infoURL
	u.infoBusy = true
	u.infoErr = ""
	u.infoMu.Unlock()
	name := strings.TrimSpace(u.infoName.Text())
	dir := strings.TrimSpace(u.infoDir.Text())
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		_, err := u.mgr.AddWithOptions(ctx, raw, dir, name, startNow)
		u.infoMu.Lock()
		u.infoBusy = false
		if err != nil {
			u.infoErr = err.Error()
		} else {
			u.infoAdded = true
		}
		u.infoMu.Unlock()
		if u.inv != nil {
			u.inv()
		}
	}()
}

// infoDialog is the modal «معلومات ملف التحميل» dialog: real name and size
// from the source probe, editable destination folder (any drive path), and
// start/later/cancel actions — the reference add flow.
func (u *UI) infoDialog(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		u.infoMu.Lock()
		probing, busy := u.infoProbing, u.infoBusy
		size, iurl, ierr, added := u.infoSize, u.infoURL, u.infoErr, u.infoAdded
		if u.infoNeedFill {
			u.infoName.SetText(u.infoNameStr)
			u.infoNeedFill = false
		}
		if u.infoDirFill {
			u.infoDir.SetText(u.infoDirStr)
			u.infoDirFill = false
		}
		u.infoMu.Unlock()
		if u.infoBrowse.Clicked(gtx) && !busy {
			start := strings.TrimSpace(u.infoDir.Text())
			go func() {
				dir, err := pickFolder(start)
				if err != nil || dir == "" {
					return // cancelled or unsupported: keep the typed path
				}
				u.infoMu.Lock()
				u.infoDirStr = dir
				u.infoDirFill = true
				u.infoMu.Unlock()
				if u.inv != nil {
					u.inv()
				}
			}()
		}
		if u.infoCancel.Clicked(gtx) {
			u.infoOpen = false
		}
		if added && !busy && ierr == "" {
			u.infoOpen = false
			u.urlEd.SetText("")
			u.infoMu.Lock()
			u.infoAdded = false
			u.infoMu.Unlock()
		}
		if !probing && !busy && ierr == "" {
			if u.infoStart.Clicked(gtx) {
				u.infoAdd(true)
			}
			if u.infoLater.Clicked(gtx) {
				u.infoAdd(false)
			}
		}
		sizeText := u.t("infoSizeUnknown")
		if size >= 0 {
			sizeText = humanBytes(size)
		}
		statusText := ""
		if probing {
			statusText = u.t("infoProbing")
		} else if busy {
			statusText = u.t("adding")
		}
		edit := func(ed *widget.Editor, hint string) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return fillRounded(gtx, 8, u.pal.bg, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(unit.Dp(10)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						e := material.Editor(u.Th, ed, hint)
						e.Color = u.pal.text
						e.HintColor = u.pal.muted
						e.TextSize = unit.Sp(13)
						return e.Layout(gtx)
					})
				})
			}
		}
		label := func(key string) layout.Widget {
			return u.lbl(12, u.pal.muted, u.t(key), u.align(), 1)
		}
		return layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				defer clip.Rect(image.Rectangle{Max: gtx.Constraints.Max}).Push(gtx.Ops).Pop()
				paint.Fill(gtx.Ops, color.NRGBA{A: 110})
				return layout.Dimensions{Size: gtx.Constraints.Max}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = gtx.Constraints.Max
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Dp(440)
					gtx.Constraints.Max.X = min(gtx.Constraints.Max.X-gtx.Dp(32), gtx.Dp(600))
					return fillRounded(gtx, 10, u.pal.card, func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(unit.Dp(14)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							urlRow := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min.X = gtx.Constraints.Max.X
								return u.lbl(11, u.pal.muted, iurl, u.align(), 2)(gtx)
							})
							status := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if statusText == "" {
									return layout.Dimensions{}
								}
								return layout.Inset{Top: unit.Dp(4)}.Layout(gtx, u.lbl(12, u.pal.accent, statusText, u.align(), 1))
							})
							sizeRow := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(8)}.Layout(gtx,
									u.lbl(13, u.pal.text, u.t("infoSize")+": "+sizeText, u.align(), 1))
							})
							errL := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if ierr == "" {
									return layout.Dimensions{}
								}
								return layout.Inset{Top: unit.Dp(4)}.Layout(gtx, u.lbl(11, u.pal.red, u.friendlyErr(ierr), u.align(), 2))
							})
							kids := []layout.FlexChild{
								layout.Rigid(u.smallBtn(&u.infoStart, u.t("infoStartBtn"), u.pal.accent, u.pal.onAccent)),
								layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
								layout.Rigid(u.smallBtn(&u.infoLater, u.t("infoLaterBtn"), u.pal.cardHi, u.pal.text)),
								layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
								layout.Rigid(u.smallBtn(&u.infoCancel, u.t("cancel"), u.pal.cardHi, u.pal.text)),
							}
							if rtl {
								kids = reversed(kids)
							}
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(u.lbl(14, u.pal.text, u.t("infoTitle"), u.align(), 1)),
								layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
								urlRow,
								status,
								layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
								layout.Rigid(label("infoName")),
								layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
								layout.Rigid(edit(&u.infoName, "")),
								layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
								sizeRow,
								layout.Rigid(label("infoSaveTo")),
								layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
										layout.Flexed(1, edit(&u.infoDir, u.t("infoSaveHint"))),
										layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
										layout.Rigid(u.smallBtn(&u.infoBrowse, "…", u.pal.cardHi, u.pal.text)),
									)
								}),
								errL,
								layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
								}),
							)
						})
					})
				})
			}),
		)
	}
}

const (
	textCancel = iota
	textUndo
	textCut
	textCopy
	textPaste
	textDelete
	textSelectAll
)

func (u *UI) runTextCommand(gtx layout.Context, cmd int) {
	gtx.Execute(key.FocusCmd{Tag: &u.urlEd})
	switch cmd {
	case textUndo:
		nativeUndo()
	case textPaste:
		u.clipAction = clipPaste
		gtx.Execute(clipboard.ReadCmd{Tag: &u.dlgTag})
	case textCut, textCopy:
		if selected := u.urlEd.SelectedText(); selected != "" {
			gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(selected))})
			if cmd == textCut {
				u.urlEd.Insert("")
			}
		}
	case textSelectAll:
		u.urlEd.SetCaret(0, utf8.RuneCountInString(u.urlEd.Text()))
	case textDelete:
		u.urlEd.Delete(1)
	}
	u.fieldCtx.Dismiss()
}

// ctxMenu is the field's right-click menu content, laid by the
// component.ContextArea at the cursor position.
func (u *UI) ctxMenu(gtx layout.Context) layout.Dimensions {
	items := []struct {
		btn *widget.Clickable
		key string
	}{
		{&u.ctxPaste, "paste"},
		{&u.ctxCut, "cut"},
		{&u.ctxCopy, "copy"},
		{&u.ctxAll, "selAll"},
		{&u.ctxDel, "remove"},
	}
	gtx.Constraints.Min.X = gtx.Dp(150)
	return fillRounded(gtx, 6, u.pal.cardHi, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(unit.Dp(1)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return fillRounded(gtx, 5, u.pal.card, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					var kids []layout.FlexChild
					for _, it := range items {
						it := it
						kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return material.Clickable(gtx, it.btn, func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx,
									u.lbl(13, u.pal.text, u.t(it.key), u.align(), 1))
							})
						}))
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
				})
			})
		})
	})
}

// queueRow holds the queue controls under the toolbar: the «queue without
// starting» toggle, the start/stop button and the schedule time fields.
func (u *UI) queueRow(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if !u.schedVisible {
			return layout.Dimensions{}
		}
		u.syncQueueLimits()
		if u.mgr != nil {
			if u.limitsSave.Clicked(gtx) {
				u.applyQueueLimits()
			}
			if u.startQueue.Clicked(gtx) {
				_ = u.mgr.StartQueue(u.activeQueue)
			}
			if u.stopQueue.Clicked(gtx) {
				u.mgr.StopQueue(u.activeQueue)
			}
			if u.schedBtn.Clicked(gtx) {
				u.applySchedule()
			}
		}
		qlabel := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if n := u.activeQueueName(); n != "" {
				return u.lbl(12, u.pal.muted, n, u.align(), 1)(gtx)
			}
			return layout.Dimensions{}
		})
		cb := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			c := material.CheckBox(u.Th, &u.queueMode, u.t("queueMode"))
			c.Color = u.pal.text
			c.IconColor = u.pal.text
			return c.Layout(gtx)
		})
		qb := layout.Rigid(u.queueButton())
		fromLbl := layout.Rigid(u.lbl(12, u.pal.muted, u.t("schedFrom"), u.align(), 1))
		startField := layout.Rigid(u.clockField(&u.startEd))
		toLbl := layout.Rigid(u.lbl(12, u.pal.muted, u.t("schedTo"), u.align(), 1))
		stopField := layout.Rigid(u.clockField(&u.stopEd))
		apply := layout.Rigid(u.smallBtn(&u.schedBtn, u.t("schedApply"), u.pal.cardHi, u.pal.text))
		gap := func(w unit.Dp) layout.FlexChild { return layout.Rigid(layout.Spacer{Width: w}.Layout) }
		kids := []layout.FlexChild{cb, gap(10), qlabel, gap(4), qb, gap(14), fromLbl, gap(4), startField, gap(6), toLbl, gap(4), stopField, gap(6), apply}
		if rtl {
			kids = reversed(kids)
		}
		row := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
		})
		infoLine := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			txt := u.schedLine()
			if txt == "" {
				return layout.Dimensions{}
			}
			return layout.Inset{Top: unit.Dp(2)}.Layout(gtx, u.lbl(11, u.pal.muted, txt, u.align(), 1))
		})
		errLine := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if u.schedErr == "" {
				return layout.Dimensions{}
			}
			return layout.Inset{Top: unit.Dp(2)}.Layout(gtx, u.lbl(11, u.pal.red, u.schedErr, u.align(), 1))
		})
		return layout.Inset{Top: unit.Dp(0), Bottom: unit.Dp(2), Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, row, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					c := material.CheckBox(u.Th, &u.schedDaily, u.t("schedDaily"))
					c.Color, c.IconColor = u.pal.text, u.pal.text
					return c.Layout(gtx)
				}), layout.Rigid(u.queueLimitsRow(rtl)), infoLine, errLine)
			})
	}
}

// activeQueueInfo returns saved values, not uncommitted editor text.
func (u *UI) activeQueueInfo() engine.QueueInfo {
	for _, q := range u.allQueues() {
		if q.ID == u.activeQueue {
			q.MaxConcurrent = max(q.MaxConcurrent, 1)
			return q
		}
	}
	return engine.QueueInfo{ID: u.activeQueue, MaxConcurrent: 1}
}

// Refresh only on a queue switch so layout never destroys an in-progress edit.
func (u *UI) syncQueueLimits() {
	if u.limitsQueue == u.activeQueue {
		return
	}
	q := u.activeQueueInfo()
	u.concurrentEd.SetText(strconv.Itoa(q.MaxConcurrent))
	u.retriesEd.SetText(strconv.Itoa(q.MaxRetries))
	u.limitsQueue = u.activeQueue
	u.schedDaily.Value = q.RepeatDaily
	u.limitsMsg = ""
	u.limitsBad = false
}

func queueNumber(s string) (int, error) {
	s = strings.Map(func(r rune) rune {
		if r >= '٠' && r <= '٩' {
			return '0' + r - '٠'
		}
		if r >= '۰' && r <= '۹' {
			return '0' + r - '۰'
		}
		return r
	}, strings.TrimSpace(s))
	// Do not silently accept signs, decimals, or missing values.
	if s == "" {
		return 0, fmt.Errorf("empty number")
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("invalid number")
		}
	}
	return strconv.Atoi(s)
}

func (u *UI) applyQueueLimits() {
	c, ce := queueNumber(u.concurrentEd.Text())
	r, re := queueNumber(u.retriesEd.Text())
	if ce != nil || re != nil || c < 1 || c > 8 || r < 0 || r > 99 {
		u.limitsMsg, u.limitsBad = u.t("queueLimitsBad"), true
		return
	}
	if u.mgr == nil {
		return
	}
	if err := u.mgr.ConfigureQueue(u.activeQueue, c, r); err != nil {
		u.limitsMsg, u.limitsBad = err.Error(), true
		return
	}
	u.limitsMsg, u.limitsBad = u.t("queueLimitsSaved"), false
}

func (u *UI) queueLimitsRow(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		kids := []layout.FlexChild{
			layout.Rigid(u.lbl(12, u.pal.muted, u.t("queueConcurrent"), u.align(), 1)),
			layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
			layout.Rigid(u.queueStepper(&u.concurrentEd, &u.concurrentMinus, &u.concurrentPlus, 1, 8)),
			layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
			layout.Rigid(u.lbl(12, u.pal.muted, u.t("queueRetries"), u.align(), 1)),
			layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
			layout.Rigid(u.queueStepper(&u.retriesEd, &u.retriesMinus, &u.retriesPlus, 0, 99)),
			layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
			layout.Rigid(u.smallBtn(&u.limitsSave, u.t("queueSave"), u.pal.cardHi, u.pal.text)),
		}
		if rtl {
			kids = reversed(kids)
		}
		return layout.Inset{Top: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
				}),
				layout.Rigid(u.lbl(11, u.pal.muted, u.t("queueLimitsHint"), u.align(), 1)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					q := u.activeQueueInfo()
					return u.lbl(11, u.pal.muted, fmt.Sprintf(u.t("queueLimitsSummary"), q.MaxConcurrent, q.MaxRetries), u.align(), 1)(gtx)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if u.limitsMsg == "" {
						return layout.Dimensions{}
					}
					col := u.pal.muted
					if u.limitsBad {
						col = u.pal.red
					}
					return u.lbl(11, col, u.limitsMsg, u.align(), 1)(gtx)
				}))
		})
	}
}

// adjustQueueNumber edits only the pending value. Saving remains explicit.
// Invalid typed text stays visible so a click cannot silently replace it.
func (u *UI) adjustQueueNumber(ed *widget.Editor, delta, lo, hi int) {
	n, err := queueNumber(ed.Text())
	if err != nil || n < lo || n > hi {
		u.limitsMsg, u.limitsBad = u.t("queueLimitsBad"), true
		return
	}
	n = max(lo, min(hi, n+delta))
	ed.SetText(strconv.Itoa(n))
	u.limitsMsg, u.limitsBad = "", false
}

func (u *UI) queueStepper(ed *widget.Editor, minus, plus *widget.Clickable, lo, hi int) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		for minus.Clicked(gtx) {
			u.adjustQueueNumber(ed, -1, lo, hi)
		}
		for plus.Clicked(gtx) {
			u.adjustQueueNumber(ed, 1, lo, hi)
		}
		button := func(c *widget.Clickable, label string) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(28), gtx.Dp(28)
				return u.smallBtn(c, label, u.pal.cardHi, u.pal.text)(gtx)
			}
		}
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(button(minus, "-")),
			layout.Rigid(u.numberField(ed)),
			layout.Rigid(button(plus, "+")))
	}
}

func (u *UI) numberField(ed *widget.Editor) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(42), gtx.Dp(48)
		return fillRounded(gtx, 6, u.pal.card, func(gtx layout.Context) layout.Dimensions {
			// Stack clears Min for its content. Restore the visible field
			// width so blank space focuses the editor too, not only glyphs.
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				e := material.Editor(u.Th, ed, "")
				e.Color, e.TextSize = u.pal.text, unit.Sp(12)
				return e.Layout(gtx)
			})
		})
	}
}

// clockField is a small HH:MM input for the schedule row.
func (u *UI) clockField(ed *widget.Editor) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Dp(52)
		gtx.Constraints.Max.X = gtx.Dp(64)
		return fillRounded(gtx, 6, u.pal.card, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4), Left: unit.Dp(6), Right: unit.Dp(6)}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					e := material.Editor(u.Th, ed, u.t("clockHint"))
					e.Color = u.pal.text
					e.HintColor = u.pal.muted
					e.TextSize = unit.Sp(12)
					return e.Layout(gtx)
				})
		})
	}
}

// applySchedule reads the two clock fields and arms the main queue. Empty
// fields clear the schedule; a set start or stop time also starts the queue
// (a future start waits for its time inside the engine).
func (u *UI) applySchedule() {
	if u.mgr == nil {
		return
	}
	sRaw, eRaw := strings.TrimSpace(u.startEd.Text()), strings.TrimSpace(u.stopEd.Text())
	now := time.Now()
	var startAt, stopAt *time.Time
	if sRaw != "" {
		hh, mm, ok := parseClock(sRaw)
		if !ok {
			u.schedErr = u.t("schedBad")
			return
		}
		t := nextClock(now, hh, mm)
		startAt = &t
	}
	if eRaw != "" {
		hh, mm, ok := parseClock(eRaw)
		if !ok {
			u.schedErr = u.t("schedBad")
			return
		}
		t := nextClock(now, hh, mm)
		if startAt != nil && !t.After(*startAt) {
			t = t.AddDate(0, 0, 1)
		}
		stopAt = &t
	}
	if u.schedDaily.Value && startAt == nil {
		u.schedErr = u.t("schedDailyBad")
		return
	}
	if err := u.mgr.ScheduleQueueDaily(u.activeQueue, startAt, stopAt, u.activeQueueInfo().MaxConcurrent, u.activeQueueInfo().MaxRetries, u.schedDaily.Value, "Local"); err != nil {
		u.schedErr = err.Error()
		return
	}
	u.schedErr = ""
	// Fields clear after applying so the hint can never be confused with
	// the active times; those show on the schedule line below the row.
	u.startEd.SetText("")
	u.stopEd.SetText("")
	if startAt != nil || stopAt != nil {
		_ = u.mgr.StartQueue(u.activeQueue)
	}
}

// allQueues lists queues from the manager, or the harness override.
func (u *UI) allQueues() []engine.QueueInfo {
	if u.queuesFake != nil {
		return u.queuesFake
	}
	if u.mgr == nil {
		return nil
	}
	return u.mgr.Queues()
}

// SetQueuesForTest overrides the queue list (screenshot harness only).
func (u *UI) SetQueuesForTest(qs []engine.QueueInfo) { u.queuesFake = qs }

// activeQueueName resolves the active queue's display name.
func (u *UI) activeQueueName() string {
	for _, q := range u.allQueues() {
		if q.ID == u.activeQueue {
			return q.Name
		}
	}
	return ""
}

// schedLine renders the queue's armed schedule with the actual resolved
// dates, so a past time rolling to tomorrow is visible, never silent.
// Times are the local time of the machine running the program.
func (u *UI) schedLine() string {
	var sAt, eAt *time.Time
	for _, q := range u.allQueues() {
		if q.ID != u.activeQueue {
			continue
		}
		if q.StartAt != nil {
			sAt = q.StartAt
		}
		if q.StopAt != nil {
			eAt = q.StopAt
		}
	}
	var parts []string
	if u.activeQueueInfo().RepeatDaily {
		parts = append(parts, u.t("schedDailyNext"))
	}
	if sAt != nil {
		parts = append(parts, u.t("schedStarts")+" "+u.clockLabel(*sAt))
	}
	if eAt != nil {
		parts = append(parts, u.t("schedStops")+" "+u.clockLabel(*eAt))
	}
	return strings.Join(parts, u.t("schedSep"))
}

var arDays = []string{"الأحد", "الاثنين", "الثلاثاء", "الأربعاء", "الخميس", "الجمعة", "السبت"}
var enDays = []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}

// clockLabel formats a resolved schedule moment: weekday, date and time.
func (u *UI) clockLabel(t time.Time) string {
	days := arDays
	if u.Lang == "en" {
		days = enDays
	}
	return fmt.Sprintf("%s %02d/%02d %02d:%02d", days[int(t.Weekday())], t.Day(), int(t.Month()), t.Hour(), t.Minute())
}

// parseClock reads "HH:MM" (24-hour). Single digits are allowed.
func parseClock(s string) (hh, mm int, ok bool) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 2 || len(parts[0]) == 0 || len(parts[0]) > 2 || len(parts[1]) != 2 {
		return 0, 0, false
	}
	for _, p := range parts {
		for _, r := range p {
			if r < '0' || r > '9' {
				return 0, 0, false
			}
		}
	}
	fmt.Sscanf(parts[0], "%d", &hh)
	fmt.Sscanf(parts[1], "%d", &mm)
	if hh > 23 || mm > 59 {
		return 0, 0, false
	}
	return hh, mm, true
}

// nextClock returns today's hh:mm, or tomorrow's when that time has passed.
func nextClock(now time.Time, hh, mm int) time.Time {
	t := time.Date(now.Year(), now.Month(), now.Day(), hh, mm, 0, 0, now.Location())
	if !t.After(now) {
		t = t.AddDate(0, 0, 1)
	}
	return t
}

// startBatchAdd queues every non-empty line of the batch editor.
func (u *UI) startBatchAdd() {
	raw := u.batchEd.Text()
	autostart := !u.queueMode.Value && !u.batchImported
	u.batchImported = false
	dir := strings.TrimSpace(u.batchDir.Text())
	u.batchEd.SetText("")
	u.batchOpen = false
	if u.mgr == nil {
		return
	}
	var urls []string
	for _, ln := range strings.Split(raw, "\n") {
		if ln = strings.TrimSpace(ln); ln != "" {
			urls = append(urls, ln)
		}
	}
	if len(urls) == 0 {
		return
	}
	u.addMu.Lock()
	u.adding, u.addErr = true, ""
	u.addMu.Unlock()
	if u.inv != nil {
		u.inv()
	}
	go func() {
		var lastErr string
		for _, raw := range urls {
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			// Reviewed list + chosen destination: start now, or leave
			// queued when «queue without starting» is on.
			_, err := u.mgr.AddWithOptions(ctx, raw, dir, "", autostart)
			cancel()
			if err != nil {
				lastErr = err.Error()
			}
			if u.inv != nil {
				u.inv()
			}
		}
		u.addMu.Lock()
		u.adding, u.addErr = false, lastErr
		u.addMu.Unlock()
		if u.inv != nil {
			u.inv()
		}
	}()
}

// RenderTextTest draws strings large for shaping/bidi review (testing).
func (u *UI) RenderTextTest(gtx layout.Context, lines []string) layout.Dimensions {
	paint.Fill(gtx.Ops, u.pal.bg)
	l := layout.List{Axis: layout.Vertical}
	return l.Layout(gtx, len(lines), func(gtx layout.Context, i int) layout.Dimensions {
		return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx,
			u.lbl(24, u.pal.text, lines[i], text.Start, 1))
	})
}

// menuItemDef describes one dropdown entry; labels can be dynamic.
type menuItemDef struct {
	label   func(u *UI) string
	checked func(u *UI) bool
}

// menuDefs defines the four top menus. Every entry is wired to a real,
// working function of the program (runMenuItem).
func (u *UI) menuDefs() [4]struct {
	titleKey string
	items    []menuItemDef
} {
	type md = struct {
		titleKey string
		items    []menuItemDef
	}
	return [4]md{
		{"menuTasks", []menuItemDef{
			{label: func(u *UI) string { return u.t("mAddLink") }},
			{label: func(u *UI) string { return u.t("mAddBatch") }},
			{label: func(u *UI) string { return u.t("mAddClip") }},
			{label: func(u *UI) string { return u.t("settings") }},
			{label: func(u *UI) string { return u.t("mExit") }},
			{label: func(u *UI) string { return u.checkText("استيراد قائمة روابط", "Import link list") }},
			{label: func(u *UI) string { return u.checkText("تصدير قائمة روابط", "Export link list") }},
		}},
		{"menuDl", []menuItemDef{
			{label: func(u *UI) string { return u.t("resumeAll") }},
			{label: func(u *UI) string { return u.t("pauseAll") }},
			{label: func(u *UI) string { return u.t("clearDone") }},
			{label: func(u *UI) string {
				l := u.t("startQueue")
				if u.queueRunning {
					l = u.t("stopQueue")
				}
				if u.queueCount > 0 {
					l = fmt.Sprintf("%s · %d", l, u.queueCount)
				}
				return l
			}},
			{label: func(u *UI) string { return u.t("mSchedRow") }, checked: func(u *UI) bool { return u.schedVisible }},
			{label: func(u *UI) string { return u.checkText("التحقق من SHA-256", "Verify SHA-256") }},
		}},
		{"menuView", []menuItemDef{
			{label: func(u *UI) string {
				if u.catsHidden {
					return u.t("mShowCats")
				}
				return u.t("mHideCats")
			}},
			{label: func(u *UI) string { return u.t("darkMode") }, checked: func(u *UI) bool { return u.Dark }},
			{label: func(u *UI) string { return u.t("lang") }},
		}},
		{"menuHelp", []menuItemDef{
			{label: func(u *UI) string { return u.t("about") }},
		}},
	}
}

// runMenuItem executes menu i item j; every case calls an existing,
// working function.
func (u *UI) runMenuItem(gtx layout.Context, i, j int) {
	switch i {
	case 0: // المهام
		switch j {
		case 0:
			u.openAddDialog(gtx)
		case 1:
			u.batchImported = false
			u.batchOpen = true
			u.batchDir.SetText(u.mgr.DownloadDir())
		case 2:
			u.clipAction = clipAddFromClip
			gtx.Execute(clipboard.ReadCmd{Tag: &u.dlgTag})
		case 3:
			u.settingsOpen = !u.settingsOpen
		case 4:
			if u.OnExit != nil {
				u.OnExit()
			}
		case 5:
			u.openLinkList(false)
			u.focusLinkList(gtx)
		case 6:
			u.openLinkList(true)
		}
	case 1: // التحميل
		if u.mgr == nil {
			return
		}
		switch j {
		case 0:
			u.mgr.StartAll()
		case 1:
			u.mgr.PauseAll()
		case 2:
			// List rows only; the files on disk stay untouched.
			u.mgr.RemoveCompleted()
		case 3:
			if u.queueRunning {
				u.mgr.StopQueue(u.activeQueue)
			} else {
				_ = u.mgr.StartQueue(u.activeQueue)
			}
		case 4:
			u.schedVisible = !u.schedVisible
		case 5:
			u.openChecksum()
		}
	case 2: // عرض
		switch j {
		case 0:
			u.catsHidden = !u.catsHidden
		case 1:
			u.SetDarkForTest(!u.Dark)
		case 2:
			if u.Lang == "ar" {
				u.Lang = "en"
			} else {
				u.Lang = "ar"
			}
		}
	case 3: // تعليمات
		u.aboutOpen = true
	}
}

// traceMenu is opt-in diagnostic logging for Windows UI regression runs.
// It never records URLs, clipboard contents or user filenames.
func (u *UI) traceMenu(message string) {
	if path := os.Getenv("MUNAZZIL_UI_TRACE"); path != "" {
		if f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600); err == nil {
			fmt.Fprintln(f, message)
			f.Close()
		}
	}
}

// menuBar is the top text menu bar: hovering a title opens its dropdown
// (the behavior in the user's reference GIF); a click toggles it. Toolbar
// icons act on click only — the two never mix.
func (u *UI) menuBar(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		// Refresh the active queue's state (moved from the old header).
		u.queueRunning, u.queueCount = false, 0
		found := false
		for _, q := range u.allQueues() {
			if q.ID == u.activeQueue {
				found = true
				u.queueRunning = q.Running
				u.queueCount = q.Count
			}
		}
		if !found {
			u.activeQueue = "main"
		}

		for {
			ev, ok := gtx.Event(key.Filter{Name: key.NameEscape})
			if !ok {
				break
			}
			if e, ok := ev.(key.Event); ok && e.State == key.Press {
				if u.aboutOpen {
					u.aboutOpen = false
				}
				u.openMenu = -1
			}
		}

		defs := u.menuDefs()
		// One passive hit region handles all titles, including switching
		// between menus while a dropdown is already visible.
		for {
			ev, ok := gtx.Event(pointer.Filter{Target: &u.titleTags[0], Kinds: pointer.Move | pointer.Enter | pointer.Press})
			if !ok {
				break
			}
			if e, ok := ev.(pointer.Event); ok {
				u.traceMenu(fmt.Sprintf("title event=%v pos=%v widths=%v", e.Kind, e.Position, u.menuWidths))
				x := int(e.Position.X)
				for i, w := range u.menuWidths {
					if x >= 0 && x < w {
						u.openMenu = i
						gtx.Execute(op.InvalidateCmd{})
						break
					}
					x -= w
				}
			}
		}
		// Press on the suppression scrim dismisses the open menu.
		for {
			ev, ok := gtx.Source.Event(pointer.Filter{Target: &u.scrimTag, Kinds: pointer.Press})
			if !ok {
				break
			}
			if e, ok := ev.(pointer.Event); ok {
				u.traceMenu(fmt.Sprintf("dismiss event=%v pos=%v", e.Kind, e.Position))
				u.openMenu = -1
				gtx.Execute(op.InvalidateCmd{})
			}
		}
		for i := range defs {
			for j := range defs[i].items {
				if u.menuBtns[i][j].Clicked(gtx) {
					u.runMenuItem(gtx, i, j)
					u.openMenu = -1
					gtx.Execute(op.InvalidateCmd{})
				}
			}
		}

		// Measure titles (fake-ops pass) for row height and dropdown anchors.
		var widths [4]int
		barH := 0
		{
			var fake op.Ops
			real := gtx.Ops
			gtx.Ops = &fake
			gtx.Constraints.Min = image.Point{}
			for i := range defs {
				d := u.menuTitleLabel(gtx, u.t(defs[i].titleKey), false)
				widths[i] = d.Size.X
				if d.Size.Y > barH {
					barH = d.Size.Y
				}
			}
			gtx.Ops = real
		}

		// Display order: logical [المهام التحميل عرض تعليمات], anchored to
		// the left edge in both languages, matching the reference UI whose
		// Arabic menu bar starts with المهام at the far left.
		order := [4]int{0, 1, 2, 3}
		var kids []layout.FlexChild
		for _, i := range order {
			i := i
			kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				dims := u.menuTitleLabel(gtx, u.t(defs[i].titleKey), u.openMenu == i)

				return dims
			}))
		}
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		dims := layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				sz := image.Pt(gtx.Constraints.Max.X, barH)
				defer clip.Rect(image.Rectangle{Max: sz}).Push(gtx.Ops).Pop()
				paint.Fill(gtx.Ops, u.pal.card)
				return layout.Dimensions{Size: sz}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				f := layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}
				return f.Layout(gtx, kids...)
			}),
		)

		u.menuWidths = widths
		{
			area := clip.Rect{Max: image.Pt(gtx.Constraints.Max.X, barH)}.Push(gtx.Ops)
			event.Op(gtx.Ops, &u.titleTags[0])
			area.Pop()
		}
		if u.openMenu >= 0 {
			// Anchors for the dropdown; the overlay layer (menuOverlay) does
			// the actual drawing on top of the whole window.
			u.menuDDW = gtx.Dp(unit.Dp(200))
			u.menuXPos = u.menuX(widths, u.openMenu, u.menuDDW, gtx.Constraints.Max.X, rtl)
			u.menuBarH = barH
		}
		return dims
	}
}

// menuOverlay draws the open menu's dropdown above the whole window: a
// transparent scrim dismisses on outside press, then the dropdown at the
// anchor recorded by menuBar.
func (u *UI) menuOverlay(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		defs := u.menuDefs()
		if u.openMenu < 0 {
			return layout.Dimensions{}
		}
		{
			// Leave menu titles interactive while a dropdown is open.
			off := op.Offset(image.Pt(0, u.menuBarH)).Push(gtx.Ops)
			area := clip.Rect{Max: image.Pt(gtx.Constraints.Max.X, gtx.Constraints.Max.Y-u.menuBarH)}.Push(gtx.Ops)
			event.Op(gtx.Ops, &u.scrimTag)
			area.Pop()
			off.Pop()
		}
		defer op.Offset(image.Pt(u.menuXPos, u.menuBarH)).Push(gtx.Ops).Pop()
		gtx.Constraints.Min = image.Point{}
		gtx.Constraints.Max.Y -= u.menuBarH
		u.menuDropdown(gtx, defs[u.openMenu].items, u.openMenu, u.menuDDW)
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}
}

// menuTitle renders one menu bar title with hover/open highlighting.
func (u *UI) menuTitle(gtx layout.Context, i int, label string, open bool) layout.Dimensions {
	return material.Clickable(gtx, &u.titleClicks[i], func(gtx layout.Context) layout.Dimensions {
		return u.menuTitleLabel(gtx, label, open)
	})
}

// Measurement must never lay out a live Clickable: doing so consumes
// input and changes its geometry a second time in the same frame.
func (u *UI) menuTitleLabel(gtx layout.Context, label string, open bool) layout.Dimensions {
	return layout.Inset{Top: unit.Dp(7), Bottom: unit.Dp(7), Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx,
		func(gtx layout.Context) layout.Dimensions {
			c := u.pal.text
			if open {
				c = u.pal.accent
			}
			return u.lbl(13, c, label, text.Middle, 1)(gtx)
		})
}

// measureMenu finds the dropdown width for a set of items (fake-ops pass).
// Unused: fake-ops measurement of material.Label returns the full offered
// width in the wasm harness, so the dropdown uses a fixed dp width instead.
func (u *UI) measureMenu(gtx layout.Context, items []menuItemDef) int {
	var fake op.Ops
	real := gtx.Ops
	gtx.Ops = &fake
	maxW := 0
	for _, it := range items {
		d := u.lbl(13, u.pal.text, it.label(u), text.Start, 1)(gtx)
		if d.Size.X > maxW {
			maxW = d.Size.X
		}
	}
	gtx.Ops = real
	maxW += gtx.Dp(56) // padding + checkmark space
	if min := gtx.Dp(170); maxW < min {
		maxW = min
	}
	return maxW
}

// menuX computes the dropdown's absolute x so it hugs its title and stays
// inside the window.
func (u *UI) menuX(widths [4]int, open, ddW, maxX int, rtl bool) int {
	// Titles lay from the left edge in order [0..3]; the dropdown's right
	// edge aligns with the open title's right edge (Arabic menus extend
	// left under the title, like the reference).
	x := 0
	for j := 0; j <= open; j++ {
		x += widths[j]
	}
	x -= ddW
	if x < 0 {
		x = 0
	}
	if x+ddW > maxX {
		x = maxX - ddW
	}
	return x
}

// menuDropdown renders the open menu's items as a palette-true column.
func (u *UI) menuDropdown(gtx layout.Context, items []menuItemDef, mi, width int) layout.Dimensions {
	gtx.Constraints.Min.X = width
	gtx.Constraints.Max.X = width
	return fillRounded(gtx, 6, u.pal.cardHi, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(unit.Dp(1)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return fillRounded(gtx, 5, u.pal.card, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					var kids []layout.FlexChild
					for j := range items {
						j := j
						kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return material.Clickable(gtx, &u.menuBtns[mi][j], func(gtx layout.Context) layout.Dimensions {
								bg, fg := u.pal.card, u.pal.text
								if u.menuBtns[mi][j].Hovered() || u.menuBtns[mi][j].Pressed() {
									bg, fg = u.pal.sky, color.NRGBA{R: 255, G: 255, B: 255, A: 255}
								}
								pointer.CursorPointer.Add(gtx.Ops)
								return fillRounded(gtx, 3, bg, func(gtx layout.Context) layout.Dimensions {
									// Fill the dropdown width so the label's edge
									// alignment actually anchors the text (a
									// content-width label aligns nothing).
									gtx.Constraints.Min.X = gtx.Constraints.Max.X
									return layout.Inset{Top: unit.Dp(7), Bottom: unit.Dp(7), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx,
										func(gtx layout.Context) layout.Dimensions {
											mark := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												if items[j].checked != nil && items[j].checked(u) {
													return checkIcon(gtx, 12, u.pal.green)
												}
												s := gtx.Dp(unit.Dp(12))
												return layout.Dimensions{Size: image.Pt(s, s)}
											})
											gap := layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout)
											lbl := layout.Flexed(1, u.lbl(13, fg, items[j].label(u), u.align(), 1))
											// Arabic menus: check column hugs the
											// right edge, text right-aligned beside
											// it; English: mark left, text left.
											row := []layout.FlexChild{mark, gap, lbl}
											if u.Lang == "ar" {
												row = []layout.FlexChild{lbl, gap, mark}
											}
											return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, row...)
										})
								})
							})
						}))
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
				})
			})
		})
	})
}

// toolbar holds the click-only action buttons, first of them «إضافة رابط»
// like the reference UI; the rest act on the selected table row.
func (u *UI) toolbar(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if u.settingsBtn.Clicked(gtx) {
			u.settingsOpen = !u.settingsOpen
		}
		if u.tbAdd.Clicked(gtx) {
			u.openAddDialog(gtx)
		}
		if sel := u.selectedInfo(); sel != nil && u.mgr != nil {
			switch {
			case u.tbResume.Clicked(gtx):
				_ = u.mgr.Start(sel.ID)
			case u.tbPause.Clicked(gtx):
				u.mgr.Pause(sel.ID)
			case u.tbRemove.Clicked(gtx):
				// Removes the row and Munazzil's own part/state files; the
				// user's downloaded file on disk is never touched.
				u.mgr.Remove(sel.ID, true)
				u.selectedID = ""
			case u.tbRedl.Clicked(gtx):
				if sel.Status == engine.StatusDone {
					go func() { _, _ = u.mgr.ReDownload(context.Background(), sel.ID) }()
				}
			case u.tbFolder.Clicked(gtx):
				openDir(sel.Dir, sel.Filename, sel.Status == engine.StatusDone)
			}
		}
		gap := func(w unit.Dp) layout.FlexChild { return layout.Rigid(layout.Spacer{Width: w}.Layout) }
		kids := []layout.FlexChild{
			layout.Rigid(u.smallBtn(&u.tbAdd, u.t("mAddLink"), u.pal.accent, u.pal.onAccent)),
			gap(10),
			layout.Rigid(u.smallBtn(&u.tbResume, u.t("resume"), u.pal.cardHi, u.pal.text)),
			gap(6),
			layout.Rigid(u.smallBtn(&u.tbPause, u.t("pause"), u.pal.cardHi, u.pal.text)),
			gap(6),
			layout.Rigid(u.smallBtn(&u.tbFolder, u.t("openDir"), u.pal.cardHi, u.pal.text)),
			gap(6),
			layout.Rigid(u.smallBtn(&u.tbRedl, u.t("redownload"), u.pal.cardHi, u.pal.text)),
			gap(6),
			layout.Rigid(u.smallBtn(&u.tbRemove, u.t("remove"), u.pal.cardHi, u.pal.text)),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				// Compact search inside the toolbar (like the reference's
				// toolbar search box); Ctrl+F still focuses it.
				gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(240))
				return fillRounded(gtx, 8, u.pal.card, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: unit.Dp(3), Bottom: unit.Dp(3), Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(gtx,
						func(gtx layout.Context) layout.Dimensions {
							e := material.Editor(u.Th, &u.searchEd, u.t("searchHint"))
							e.Color = u.pal.text
							e.HintColor = u.pal.muted
							e.TextSize = unit.Sp(12)
							return e.Layout(gtx)
						})
				})
			}),
			gap(6),
			layout.Rigid(u.smallBtn(&u.settingsBtn, u.t("settings"), u.pal.cardHi, u.pal.text)),
		}
		if rtl {
			kids = reversed(kids)
		}
		return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(4), Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
			})
	}
}

// selectedInfo returns the snapshot row matching the current selection.
func (u *UI) selectedInfo() *engine.Info {
	for i := range u.lastSnap {
		if u.lastSnap[i].ID == u.selectedID {
			return &u.lastSnap[i]
		}
	}
	return nil
}

// queueButton is the single header control for the main queue: it starts
// a stopped queue and stops a running one, showing the item count.
func (u *UI) queueButton() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		label := u.t("startQueue")
		btn := &u.startQueue
		bg, fg := u.pal.cardHi, u.pal.text
		if u.queueRunning {
			label = u.t("stopQueue")
			btn = &u.stopQueue
			bg, fg = u.pal.accent, u.pal.onAccent
		}
		if u.queueCount > 0 {
			label = fmt.Sprintf("%s · %d", label, u.queueCount)
		}
		return u.smallBtn(btn, label, bg, fg)(gtx)
	}
}

// settingsPanel holds the dark-mode switch, the speed limiter and the
// about section with the clickable team link.
func (u *UI) settingsPanel(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if !u.settingsOpen {
			return layout.Dimensions{}
		}
		if u.darkSwitch.Update(gtx) {
			u.SetDarkForTest(u.darkSwitch.Value)
			u.saveSettings()
		}
		if u.catDirsSwitch.Update(gtx) && u.mgr != nil {
			u.mgr.SetCategoryDirs(u.catDirsSwitch.Value)
		}
		if u.limitApply.Clicked(gtx) {
			u.ApplyRateLimit()
		}
		if u.visitBtn.Clicked(gtx) {
			openURL(SudanNetURL)
		}
		return layout.Inset{Left: unit.Dp(14), Right: unit.Dp(14), Bottom: unit.Dp(4)}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				return fillRounded(gtx, 8, u.pal.card, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						darkLbl := layout.Rigid(u.lbl(13, u.pal.text, u.t("darkMode"), u.align(), 1))
						gap := layout.Flexed(1, layout.Spacer{}.Layout)
						sw := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							s := material.Switch(u.Th, &u.darkSwitch, "")
							s.Color.Enabled = u.pal.accent
							s.Color.Disabled = u.pal.track
							return s.Layout(gtx)
						})
						darkKids := []layout.FlexChild{darkLbl, gap, sw}
						if rtl {
							darkKids = reversed(darkKids)
						}
						catLbl := layout.Rigid(u.lbl(13, u.pal.text, u.t("catDirs"), u.align(), 1))
						catGap := layout.Flexed(1, layout.Spacer{}.Layout)
						catSw := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							s := material.Switch(u.Th, &u.catDirsSwitch, "")
							s.Color.Enabled = u.pal.accent
							s.Color.Disabled = u.pal.track
							return s.Layout(gtx)
						})
						catKids := []layout.FlexChild{catLbl, catGap, catSw}
						if rtl {
							catKids = reversed(catKids)
						}
						catRow := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, catKids...)
						})
						catHint := layout.Rigid(u.lbl(11, u.pal.muted, u.t("catDirsHint"), u.align(), 1))
						queuesLbl := layout.Rigid(u.lbl(13, u.pal.text, u.t("queues"), u.align(), 1))
						queueRows := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							var kids []layout.FlexChild
							for _, q := range u.allQueues() {
								q := q
								clk := u.queueClicks[q.ID]
								if clk == nil {
									clk = &widget.Clickable{}
									u.queueClicks[q.ID] = clk
								}
								if clk.Clicked(gtx) {
									u.activeQueue = q.ID
								}
								label := q.Name
								if q.Count > 0 {
									label = fmt.Sprintf("%s · %d", q.Name, q.Count)
								}
								if q.Running {
									label += " •"
								}
								bg, fg := u.pal.cardHi, u.pal.text
								if q.ID == u.activeQueue {
									bg, fg = u.pal.accent, u.pal.onAccent
								}
								kids = append(kids, layout.Rigid(u.smallBtn(clk, label, bg, fg)), layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout))
							}
							newEd := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min.X = gtx.Dp(120)
								gtx.Constraints.Max.X = gtx.Dp(160)
								return fillRounded(gtx, 6, u.pal.bg, func(gtx layout.Context) layout.Dimensions {
									return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4), Left: unit.Dp(8), Right: unit.Dp(8)}.Layout(gtx,
										func(gtx layout.Context) layout.Dimensions {
											e := material.Editor(u.Th, &u.newQueueEd, u.t("queueNameHint"))
											e.Color = u.pal.text
											e.HintColor = u.pal.muted
											e.TextSize = unit.Sp(12)
											return e.Layout(gtx)
										})
								})
							})
							createBtn := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if u.newQueueBtn.Clicked(gtx) && u.mgr != nil {
									if _, err := u.mgr.CreateQueue(u.newQueueEd.Text()); err == nil {
										u.newQueueEd.SetText("")
									}
								}
								return u.smallBtn(&u.newQueueBtn, u.t("newQueueBtn"), u.pal.cardHi, u.pal.text)(gtx)
							})
							kids = append(kids, newEd, layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout), createBtn)
							if rtl {
								kids = reversed(kids)
							}
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
						})
						limitLbl := layout.Rigid(u.lbl(13, u.pal.text, u.t("speedLimit"), u.align(), 1))
						limitEd := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Dp(80)
							gtx.Constraints.Max.X = gtx.Dp(100)
							return fillRounded(gtx, 6, u.pal.bg, func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4), Left: unit.Dp(8), Right: unit.Dp(8)}.Layout(gtx,
									func(gtx layout.Context) layout.Dimensions {
										e := material.Editor(u.Th, &u.limitEd, "0")
										e.Color = u.pal.text
										e.HintColor = u.pal.muted
										e.TextSize = unit.Sp(12)
										return e.Layout(gtx)
									})
							})
						})
						limitBtn := layout.Rigid(u.smallBtn(&u.limitApply, u.t("apply"), u.pal.accent, u.pal.onAccent))
						limitHint := layout.Rigid(u.lbl(11, u.pal.muted, u.t("speedHint"), u.align(), 1))
						limGap := layout.Flexed(1, layout.Spacer{}.Layout)
						limitKids := []layout.FlexChild{limitLbl, layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout), limitEd, layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout), limitBtn, layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout), limitHint, limGap}
						if rtl {
							limitKids = reversed(limitKids)
						}
						aboutLbl := layout.Rigid(u.lbl(13, u.pal.text, u.t("about"), u.align(), 1))
						aboutTxt := layout.Rigid(u.lbl(11, u.pal.muted, u.t("aboutText")+" "+u.t("team"), u.align(), 1))
						visitBtn := layout.Rigid(u.smallBtn(&u.visitBtn, u.t("visit"), u.pal.cardHi, u.pal.text))
						aGap := layout.Flexed(1, layout.Spacer{}.Layout)
						aboutKids := []layout.FlexChild{aboutLbl, aGap, visitBtn}
						if rtl {
							aboutKids = reversed(aboutKids)
						}
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, darkKids...)
							}),
							catRow,
							catHint,
							queuesLbl,
							queueRows,
							layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, limitKids...)
							}),
							layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, aboutKids...)
							}),
							aboutTxt,
						)
					})
				})
			})
	}
}

// Column widths (dp) for the downloads table: file flexes, the rest fixed.
const (
	colStatusW   = 112
	colSizeW     = 120
	colProgressW = 64
	colSpeedW    = 84
)

// listArea renders downloads as a dense, readable table - file, status,
// size, progress and speed columns like the reference UI - instead of the
// old large cards. Rows are selected with a click; toolbar and التحميل
// menu actions operate on the selection.
func (u *UI) listArea(rtl bool, snap []engine.Info, speeds map[string]int64) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if len(snap) == 0 {
			return layout.Inset{Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					// Arabic center-aligned text needs the actual available paragraph
					// width, not a glyph-width box whose bidi origin can lie off-screen.
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return u.lbl(13, u.pal.muted, u.t("empty"), text.Middle, 3)(gtx)
				})
			})
		}
		return layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(2), Left: unit.Dp(8), Right: unit.Dp(8)}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(u.tableHeader(rtl)),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return u.list.Layout(gtx, len(snap), func(gtx layout.Context, i int) layout.Dimensions {
							in := snap[len(snap)-1-i] // newest on top
							return u.downloadRow(gtx, rtl, in, speeds)
						})
					}),
				)
			})
	}
}

// tableRow lays one table line of cells in the shared column widths;
// logical order is [file, status, size, progress, speed], flipped for RTL
// so the file column sits at the start (right) edge.
// rowH is the fixed table row height: uniform rows keep the vertical
// column rules unbroken, like the reference grid.
const rowH = unit.Dp(36)

func (u *UI) tableRowCells(gtx layout.Context, rtl bool, file, status, size, progress, speed layout.Widget) layout.Dimensions {
	cell := func(w unit.Dp, wd layout.Widget) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Dp(w)
			gtx.Constraints.Max.X = gtx.Dp(w)
			gtx.Constraints.Min.Y = gtx.Dp(rowH)
			gtx.Constraints.Max.Y = gtx.Dp(rowH)
			return layout.Inset{Left: unit.Dp(6), Right: unit.Dp(6)}.Layout(gtx, wd)
		})
	}
	fileCell := layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.Y = gtx.Dp(rowH)
		gtx.Constraints.Max.Y = gtx.Dp(rowH)
		return layout.Inset{Left: unit.Dp(6), Right: unit.Dp(6)}.Layout(gtx, file)
	})
	rule := func() layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			w, h := gtx.Dp(1), gtx.Dp(rowH)
			defer clip.Rect(image.Rectangle{Max: image.Pt(w, h)}).Push(gtx.Ops).Pop()
			paint.Fill(gtx.Ops, u.pal.sep)
			return layout.Dimensions{Size: image.Pt(w, h)}
		})
	}
	kids := []layout.FlexChild{
		fileCell,
		rule(),
		cell(colStatusW, status),
		rule(),
		cell(colSizeW, size),
		rule(),
		cell(colProgressW, progress),
		rule(),
		cell(colSpeedW, speed),
	}
	if rtl {
		kids = reversed(kids)
	}
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
}

// tableHeader is the fixed column header above the scrolling rows.
func (u *UI) tableHeader(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		h := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			lbl := func(key string) layout.Widget { return u.lbl(11, u.pal.text, u.t(key), u.align(), 1) }
			return u.tableRowCells(gtx, rtl, lbl("colFile"), lbl("colStatus"), lbl("colSize"), lbl("colProgress"), lbl("colSpeed"))
		})
		sep := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			h := gtx.Dp(1)
			defer clip.Rect(image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, h)}).Push(gtx.Ops).Pop()
			paint.Fill(gtx.Ops, u.pal.sep)
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, h)}
		})
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, h, sep)
	}
}

// friendlyErr maps raw engine errors (Go network strings, in English) to a
// short contained message in the UI language. The raw text overflowed the
// row and told the user nothing; the full error stays in the engine state.
func (u *UI) friendlyErr(raw string) string {
	l := strings.ToLower(raw)
	switch {
	case strings.Contains(l, "404"), strings.Contains(l, "not found"):
		return u.t("errNotFound")
	case strings.Contains(l, "403"), strings.Contains(l, "forbidden"):
		return u.t("errForbidden")
	case strings.Contains(l, "no space"), strings.Contains(l, "disk full"):
		return u.t("errDisk")
	case strings.Contains(l, "dial tcp"), strings.Contains(l, "connectex"),
		strings.Contains(l, "connection refused"), strings.Contains(l, "no such host"),
		strings.Contains(l, "timeout"), strings.Contains(l, "timed out"),
		strings.Contains(l, "deadline exceeded"),
		strings.Contains(l, "connection reset"), strings.Contains(l, "eof"):
		return u.t("errNetwork")
	default:
		return u.t("errGeneric")
	}
}

// tableRow renders one download as a dense selectable line.
func (u *UI) downloadRow(gtx layout.Context, rtl bool, in engine.Info, speeds map[string]int64) layout.Dimensions {
	b := u.btns(in.ID)
	if b.sel.Clicked(gtx) {
		u.selectedID = in.ID
	}
	st, stc := u.statusOf(in.Status)
	frac := float32(0)
	if in.Size > 0 {
		frac = float32(in.Done) / float32(in.Size)
	}
	if in.Status == engine.StatusDone {
		frac = 1
	}
	bar := u.pal.accent
	switch in.Status {
	case engine.StatusDone:
		bar = u.pal.green // owner preference: green on completion
	case engine.StatusError:
		bar = u.pal.red
	}
	size := u.t("unknown")
	if in.Size > 0 {
		size = fmt.Sprintf("%s / %s", humanBytes(in.Done), humanBytes(in.Size))
	}
	speed := "—"
	if in.Status == engine.StatusRunning && speeds[in.ID] > 0 {
		speed = humanBytes(speeds[in.ID]) + "/s"
	}
	selected := u.selectedID == in.ID
	row := material.Clickable(gtx, &b.sel, func(gtx layout.Context) layout.Dimensions {
		bg := u.pal.bg
		if selected {
			bg = u.pal.cardHi
		}
		return fillRounded(gtx, 4, bg, func(gtx layout.Context) layout.Dimensions {
			return u.tableRowCells(gtx, rtl,
				u.filenameLabel(rtl, in.Filename),
				func(gtx layout.Context) layout.Dimensions {
					// The label must not grab the whole cell width (that is
					// what pushed the dot onto its own line): cap it, then
					// lay dot and text on one horizontal line.
					dot := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Right: unit.Dp(5), Left: unit.Dp(2)}.Layout(gtx, circle(gtx.Dp(5), stc))
					})
					lbl := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = 0
						if m := gtx.Dp(colStatusW) - gtx.Dp(26); gtx.Constraints.Max.X > m {
							gtx.Constraints.Max.X = m
						}
						return u.lbl(11, stc, st, u.align(), 1)(gtx)
					})
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, dot, lbl)
				},
				u.lbl(11, u.pal.text, size, u.align(), 1),
				func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(u.lbl(11, u.pal.text, fmt.Sprintf("%d%%", int(frac*100)), u.align(), 1)),
						layout.Rigid(layout.Spacer{Height: unit.Dp(3)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.progress(gtx, frac, bar) }),
					)
				},
				u.lbl(11, u.pal.text, speed, u.align(), 1),
			)
		})
	})
	rule := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		h := gtx.Dp(1)
		defer clip.Rect(image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, h)}).Push(gtx.Ops).Pop()
		paint.Fill(gtx.Ops, u.pal.track)
		return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, h)}
	})
	if in.Status != engine.StatusError || in.Err == "" {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return row }), rule)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return row }),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(12), Right: unit.Dp(12), Bottom: unit.Dp(3)}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					// Record then clip to the cell: a long message must never
					// paint outside the row the way raw network errors did.
					m := op.Record(gtx.Ops)
					dims := u.lbl(10, u.pal.red, u.friendlyErr(in.Err), u.align(), 1)(gtx)
					c := m.Stop()
					max := dims.Size
					if max.X > gtx.Constraints.Max.X {
						max.X = gtx.Constraints.Max.X
					}
					if max.Y > gtx.Constraints.Max.Y {
						max.Y = gtx.Constraints.Max.Y
					}
					defer clip.Rect(image.Rectangle{Max: max}).Push(gtx.Ops).Pop()
					c.Add(gtx.Ops)
					return dims
				})
		}),
		rule,
	)
}

// Vector icons: the bundled Cairo font has no check/cross glyphs, so a
// font mark renders as an empty box; strokes always draw.
func xIcon(gtx layout.Context, dpd int, col color.NRGBA) layout.Dimensions {
	s := gtx.Dp(unit.Dp(dpd))
	var p clip.Path
	p.Begin(gtx.Ops)
	m := float32(s) * 0.24
	e := float32(s) - m
	p.MoveTo(f32.Pt(m, m))
	p.LineTo(f32.Pt(e, e))
	p.MoveTo(f32.Pt(e, m))
	p.LineTo(f32.Pt(m, e))
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: p.End(), Width: float32(s) * 0.13}.Op())
	return layout.Dimensions{Size: image.Pt(s, s)}
}

func checkIcon(gtx layout.Context, dpd int, col color.NRGBA) layout.Dimensions {
	s := gtx.Dp(unit.Dp(dpd))
	f := float32(s)
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(f*0.15, f*0.55))
	p.LineTo(f32.Pt(f*0.42, f*0.8))
	p.LineTo(f32.Pt(f*0.85, f*0.22))
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: p.End(), Width: f * 0.16}.Op())
	return layout.Dimensions{Size: image.Pt(s, s)}
}

func (u *UI) filenameLabel(rtl bool, name string) layout.Widget {
	// Arabic name with an extension: shape the two as separate labels so
	// no bidi reordering can jam them. Correct UAX#9 for "اسم.mp4" in an
	// RTL paragraph places the extension letters left of the name with
	// the dot BETWEEN them (visual: "mp4.اسم"), so the extension label
	// is its letters + a trailing dot, forced LTR, laid left of the name.
	base, ext := name, ""
	if rtl && startsArabic(name) {
		if i := strings.LastIndex(name, "."); i > 0 && i < len(name)-1 {
			base, ext = name[:i], name[i+1:]+"."
		}
	}
	return func(gtx layout.Context) layout.Dimensions {
		if ext == "" {
			lbl := u.lbl(14, u.pal.text, name, u.align(), 1)
			if rtl {
				return layout.E.Layout(gtx, lbl)
			}
			return layout.W.Layout(gtx, lbl)
		}
		return layout.E.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(u.ltrLabel(14, u.pal.text, ext)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = 0
					return u.lbl(14, u.pal.text, base, text.Start, 1)(gtx)
				}),
			)
		})
	}
}

func (u *UI) footer(gtx layout.Context) layout.Dimensions {
	// The first phrase («فريق سودان نت») is a clickable link to the team's
	// site, shown in the accent color.
	if u.linkBtn.Clicked(gtx) {
		openURL(SudanNetURL)
	}
	// Separate widgets per phrase, for the same bidi-jam reason as the
	// size line; layout.Center keeps the row horizontally centered.
	parts := strings.Split(u.t("footer"), " · ")
	return layout.UniformInset(unit.Dp(7)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		var kids []layout.FlexChild
		for i, p := range parts {
			p := p
			if i > 0 {
				kids = append(kids,
					layout.Rigid(layout.Spacer{Width: unit.Dp(5)}.Layout),
					layout.Rigid(u.lbl(10, u.pal.muted, "·", text.Start, 1)),
					layout.Rigid(layout.Spacer{Width: unit.Dp(5)}.Layout))
			}
			if i == 0 {
				kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return material.Clickable(gtx, &u.linkBtn, func(gtx layout.Context) layout.Dimensions {
						return u.lbl(10, u.pal.accent, p, text.Start, 1)(gtx)
					})
				}))
				continue
			}
			kids = append(kids, layout.Rigid(u.lbl(10, u.pal.muted, p, text.Start, 1)))
		}
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
		})
	})
}

// sizeParts returns the size/speed line as separate segments so each
// renders in its own direction with real spacing between them.
func (u *UI) sizeParts(in engine.Info, speeds map[string]int64) []string {
	var parts []string
	if in.Size > 0 {
		parts = append(parts, fmt.Sprintf("%s / %s", humanBytes(in.Done), humanBytes(in.Size)))
	} else {
		parts = append(parts, humanBytes(in.Done), u.t("unknown"))
	}
	if sp := speeds[in.ID]; in.Status == engine.StatusRunning && sp > 0 {
		parts = append(parts, humanBytes(sp)+"/s")
		if in.Size > 0 {
			eta := time.Duration((in.Size-in.Done)/sp) * time.Second
			parts = append(parts, u.t("remaining")+" "+formatDur(eta))
		}
	}
	return parts
}

func (u *UI) statusOf(st engine.Status) (string, color.NRGBA) {
	switch st {
	case engine.StatusRunning:
		return u.t("stRunning"), u.pal.sky
	case engine.StatusPaused:
		return u.t("stPaused"), u.pal.accent
	case engine.StatusDone:
		return u.t("stDone"), u.pal.green
	case engine.StatusError:
		return u.t("stError"), u.pal.red
	default:
		return u.t("stQueued"), u.pal.muted
	}
}

func (u *UI) startAdd(raw string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return
	}
	u.addMu.Lock()
	u.adding = true
	u.addErr = ""
	u.addMu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var err error
		if u.queueMode.Value {
			_, err = u.mgr.AddToQueueID(ctx, raw, u.activeQueue)
		} else {
			_, err = u.mgr.Add(ctx, raw)
		}
		u.addMu.Lock()
		u.adding = false
		if err != nil {
			u.addErr = err.Error()
		} else {
			u.urlEd.SetText("")
		}
		u.addMu.Unlock()
		if u.inv != nil {
			u.inv()
		}
	}()
}

func (u *UI) btns(id string) *rowBtns {
	b, ok := u.rows[id]
	if !ok {
		b = &rowBtns{}
		u.rows[id] = b
	}
	return b
}

func (u *UI) t(key string) string {
	if m, ok := tr[u.Lang]; ok {
		if s, ok := m[key]; ok {
			return s
		}
	}
	return key
}

func (u *UI) align() text.Alignment {
	if u.Lang == "ar" {
		return text.End
	}
	return text.Start
}

func (u *UI) lbl(sz unit.Sp, c color.NRGBA, s string, al text.Alignment, maxLines int) layout.Widget {
	rtlText := startsArabic(s)
	return func(gtx layout.Context) layout.Dimensions {
		if rtlText {
			// Paragraph direction follows the system locale, not the
			// text. Force RTL for Arabic-led strings or mixed text like
			// "أغاني 2026.mp3" jams at the script boundary; swap logical
			// alignment so Start/End keep pointing at the same edge.
			gtx.Locale.Direction = system.RTL
			if al == text.Start {
				al = text.End
			} else if al == text.End {
				al = text.Start
			}
		}
		if !rtlText {
			// Never inherit the ambient direction: in the Arabic UI it is
			// RTL, which flips leading/trailing neutrals in Latin strings
			// (".zip" becomes "zip."). Every label gets an explicit
			// paragraph direction.
			gtx.Locale.Direction = system.LTR
		}
		l := material.Label(u.Th, sz, s)
		l.Color = c
		l.Alignment = al
		l.MaxLines = maxLines
		return l.Layout(gtx)
	}
}

// startsArabic reports whether the first strong character is Arabic.
// ltrLabel shapes a string in an explicit LTR paragraph regardless of
// the UI language, for fragments that must render exactly as written.
func (u *UI) ltrLabel(sz unit.Sp, c color.NRGBA, s string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Locale.Direction = system.LTR
		l := material.Label(u.Th, sz, s)
		l.Color = c
		l.MaxLines = 1
		return l.Layout(gtx)
	}
}

func startsArabic(s string) bool {
	for _, r := range s {
		switch {
		case r >= 0x0600 && r <= 0x06FF || r >= 0xFB50 && r <= 0xFEFF:
			return true
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			return false
		}
	}
	return false
}

func (u *UI) smallBtn(b *widget.Clickable, s string, bg, fg color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		bs := material.Button(u.Th, b, s)
		if b.Hovered() || b.Pressed() {
			bg = u.pal.sky
			fg = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		}
		bs.Background = bg
		bs.Color = fg
		bs.TextSize = unit.Sp(12)
		bs.CornerRadius = unit.Dp(6)
		bs.Inset = layout.Inset{Top: unit.Dp(5), Bottom: unit.Dp(5), Left: unit.Dp(10), Right: unit.Dp(10)}
		return bs.Layout(gtx)
	}
}

// circle draws a small filled disc.
func circle(d int, c color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if d <= 0 {
			d = 1
		}
		paint.FillShape(gtx.Ops, c, clip.Ellipse(image.Rectangle{Max: image.Pt(d, d)}).Op(gtx.Ops))
		return layout.Dimensions{Size: image.Pt(d, d)}
	}
}

// progress draws the progress bar in c over a quiet track.
func (u *UI) progress(gtx layout.Context, frac float32, c color.NRGBA) layout.Dimensions {
	h := gtx.Dp(6)
	w := gtx.Constraints.Max.X
	if w <= 0 {
		w = 1
	}
	paint.FillShape(gtx.Ops, u.pal.track, clip.UniformRRect(image.Rect(0, 0, w, h), h/2).Op(gtx.Ops))
	fw := int(float32(w) * frac)
	if fw > 0 {
		paint.FillShape(gtx.Ops, c, clip.UniformRRect(image.Rect(0, 0, fw, h), h/2).Op(gtx.Ops))
	}
	return layout.Dimensions{Size: image.Pt(w, h)}
}

// fillRounded lays w out over a rounded background.
func fillRounded(gtx layout.Context, radius int, c color.NRGBA, w layout.Widget) layout.Dimensions {
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			// Fill the offered width; height follows the content. Stack
			// feeds Expanded children the content size as Min, so taking
			// Min.X here would shrink the background to the text.
			sz := gtx.Constraints.Min
			sz.X = gtx.Constraints.Max.X
			if sz.X <= 0 {
				sz.X = 1
// Visual identity: Sudan Net team, navy and gold, Cairo font.
package ui

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/font/opentype"
	"gioui.org/io/clipboard"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/io/system"
	"gioui.org/io/transfer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"gioui.org/x/component"

	"io"

	"munazzil/engine"
)

//go:embed assets/cairo.ttf
var cairoTTF []byte

// palette is one color scheme. Light is the default (per the owner's
// request); dark is optional from the settings panel and persisted.
type palette struct {
	bg, card, cardHi, text, muted, track, sep color.NRGBA
	accent, onAccent                          color.NRGBA
	green, red, sky                           color.NRGBA
}

var palLight = palette{
	bg:       color.NRGBA{0xF0, 0xF1, 0xF3, 0xFF},
	card:     color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF},
	cardHi:   color.NRGBA{0xE9, 0xED, 0xF4, 0xFF},
	text:     color.NRGBA{0x1A, 0x22, 0x33, 0xFF},
	muted:    color.NRGBA{0x5B, 0x6B, 0x7C, 0xFF},
	track:    color.NRGBA{0xDC, 0xE1, 0xE9, 0xFF},
	sep:      color.NRGBA{0xC3, 0xCB, 0xD7, 0xFF},
	accent:   color.NRGBA{0xD9, 0xA6, 0x2E, 0xFF},
	onAccent: color.NRGBA{0x0B, 0x1F, 0x3A, 0xFF},
	green:    color.NRGBA{0x1B, 0x9E, 0x67, 0xFF},
	red:      color.NRGBA{0xD4, 0x3D, 0x42, 0xFF},
	sky:      color.NRGBA{0x0B, 0x7F, 0xC2, 0xFF},
}

var palDark = palette{
	bg:       color.NRGBA{0x0B, 0x1F, 0x3A, 0xFF},
	card:     color.NRGBA{0x12, 0x2A, 0x4D, 0xFF},
	cardHi:   color.NRGBA{0x1A, 0x35, 0x5E, 0xFF},
	text:     color.NRGBA{0xF5, 0xF1, 0xE6, 0xFF},
	muted:    color.NRGBA{0x9F, 0xB3, 0xC8, 0xFF},
	track:    color.NRGBA{0x1E, 0x3A, 0x5F, 0xFF},
	sep:      color.NRGBA{0x2E, 0x4A, 0x74, 0xFF},
	accent:   color.NRGBA{0xE3, 0xB2, 0x3C, 0xFF},
	onAccent: color.NRGBA{0x0B, 0x1F, 0x3A, 0xFF},
	green:    color.NRGBA{0x34, 0xD3, 0x99, 0xFF},
	red:      color.NRGBA{0xE5, 0x48, 0x4D, 0xFF},
	sky:      color.NRGBA{0x19, 0xC2, 0xFF, 0xFF},
}

var tr = map[string]map[string]string{
	"ar": {
		"appTitle":           "منزّل",
		"subtitle":           "نسخة تجريبية · فريق سودان نت",
		"addHint":            "ألصق رابط التحميل هنا…",
		"paste":              "لصق",
		"batch":              "إضافة جماعية",
		"batchTitle":         "إضافة روابط دفعة واحدة",
		"batchHint":          "ألصق الروابط هنا — كل رابط في سطر…",
		"fromClip":           "من الحافظة",
		"addAll":             "إضافة الكل",
		"cancel":             "إلغاء",
		"clearDone":          "حذف المكتملة",
		"redownload":         "إعادة",
		"searchHint":         "بحث بالاسم… (Ctrl+F)",
		"speedLimit":         "محدد السرعة (KB/s)",
		"speedHint":          "0 = بلا حد",
		"apply":              "تطبيق",
		"about":              "حول البرنامج",
		"team":               "فريق سودان نت",
		"aboutText":          "منزّل — نسخة تجريبية v0.10 · الحقوق:",
		"visit":              "زيارة الموقع",
		"noResults":          "لا نتائج مطابقة",
		"categories":         "الفئات",
		"catAll":             "كل التحميلات",
		"catDone":            "المكتملة",
		"catPending":         "غير المكتملة",
		"cat_archives":       "مضغوطة",
		"cat_documents":      "مستندات",
		"cat_music":          "موسيقى",
		"cat_programs":       "برامج",
		"cat_video":          "فيديو",
		"cat_other":          "أخرى",
		"queues":             "الطوابير",
		"queueLabel":         "الطابور:",
		"newQueueBtn":        "إنشاء",
		"queueNameHint":      "اسم الطابور الجديد",
		"catDirs":            "مجلد لكل فئة",
		"catDirsHint":        "التنزيلات الجديدة فقط — الحالية تبقى مكانها",
		"queueMode":          "أضف للطابور دون بدء",
		"startQueue":         "بدء الطابور",
		"stopQueue":          "إيقاف الطابور",
		"schedFrom":          "من",
		"schedTo":            "إلى",
		"schedApply":         "تطبيق الجدولة",
		"schedDaily":         "التكرار يومياً بتوقيت الجهاز",
		"schedDailyBad":      "التكرار اليومي يتطلب وقت بدء",
		"schedDailyNext":     "جدولة يومية بتوقيت الجهاز",
		"queueConcurrent":    "ملفات معاً (1-8)",
		"queueRetries":       "إعادات (0-99)",
		"queueSave":          "حفظ الحدود",
		"queueLimitsHint":    "0 = إعادة بلا حد · انتظار 30 ثانية لكل ملف فاشل",
		"queueLimitsBad":     "التزامن من 1 إلى 8 والإعادات من 0 إلى 99",
		"queueLimitsSaved":   "حُفظت الحدود لهذا الطابور",
		"queueLimitsSummary": "الحدود المحفوظة: %d ملفات معاً · %d إعادات (0 بلا حد)",
		"schedBad":           "صيغة الوقت: 14:30",
		"clockHint":          "14:30",
		"schedStarts":        "يبدأ",
		"schedStops":         "يتوقف",
		"schedSep":           " · ",
		"queueEmpty":         "الطابور فارغ",
		"addBtn":             "تنزيل",
		"adding":             "جارٍ فحص الرابط…",
		"infoTitle":          "معلومات ملف التحميل",
		"infoProbing":        "جارٍ قراءة بيانات الملف من المصدر…",
		"infoName":           "اسم الملف",
		"infoSize":           "الحجم",
		"infoSizeUnknown":    "حجم غير معروف",
		"infoSaveTo":         "الحفظ في",
		"infoSaveHint":       "اكتب مسار أي مجلد أو قرص عندك",
		"infoStartBtn":       "بدء التحميل",
		"infoLaterBtn":       "التحميل لاحقاً",
		"pauseAll":           "إيقاف الكل",
		"resumeAll":          "استئناف الكل",
		"pause":              "إيقاف",
		"resume":             "استئناف",
		"remove":             "إزالة",
		"openDir":            "المجلد",
		"stRunning":          "يُحمّل الآن",
		"stPaused":           "متوقف مؤقتاً",
		"stDone":             "مكتمل",
		"stError":            "خطأ",
		"errNetwork":         "تعذّر الاتصال بالخادم. تحقّق من الشبكة وحاول مرة ثانية.",
		"errNotFound":        "الملف غير موجود على الخادم (404). تحقّق من الرابط.",
		"errForbidden":       "الخادم رفض الوصول إلى الملف (403).",
		"errDisk":            "لا توجد مساحة كافية على القرص.",
		"errGeneric":         "حدث خطأ أثناء التنزيل. حاول مرة ثانية.",
		"stQueued":           "في الانتظار",
		"remaining":          "متبقٍ",
		"unknown":            "حجم غير معروف",
		"empty":              "ألصق رابطاً في الأعلى لبدء أول تنزيل\nتقسيم متوازٍ واستكمال بعد الانقطاع",
		"footer":             "فريق سودان نت · © 2026 · مجاني ومفتوح المصدر · بلا إعلانات ولا تتبع",
		"lang":               "English",
		"settings":           "الإعدادات",
		"darkMode":           "الوضع الداكن",
		"menuTasks":          "المهام",
		"menuDl":             "التحميل",
		"menuView":           "عرض",
		"menuHelp":           "تعليمات",
		"mAddLink":           "إضافة رابط جديد",
		"mAddBatch":          "إضافة روابط متعددة",
		"mAddClip":           "إضافة من الحافظة",
		"mExit":              "خروج",
		"mHideCats":          "إخفاء الفئات",
		"mShowCats":          "إظهار الفئات",
		"addLinkTitle":       "إدخال رابط جديد للتحميل",
		"colFile":            "الملف",
		"colStatus":          "الحالة",
		"colSize":            "الحجم",
		"colProgress":        "التقدم",
		"colSpeed":           "السرعة",
		"cut":                "قص",
		"copy":               "نسخ",
		"selAll":             "تحديد الكل",
		"pasteEmpty":         "الحافظة فارغة أو لا تحوي نصاً",
		"clipNoURL":          "الحافظة لا تحوي رابط تحميل",
		"ok":                 "موافق",
		"closeCats":          "إغلاق",
		"mSchedRow":          "صف الجدولة",
	},
	"en": {
		"appTitle":           "Munazzil",
		"subtitle":           "Trial build · Sudan Net Team",
		"addHint":            "Paste a download link here…",
		"paste":              "Paste",
		"batch":              "Batch add",
		"batchTitle":         "Add multiple links",
		"batchHint":          "Paste links here — one per line…",
		"fromClip":           "From clipboard",
		"addAll":             "Add all",
		"cancel":             "Cancel",
		"clearDone":          "Clear done",
		"redownload":         "Retry",
		"searchHint":         "Search by name… (Ctrl+F)",
		"speedLimit":         "Speed limit (KB/s)",
		"speedHint":          "0 = unlimited",
		"apply":              "Apply",
		"about":              "About",
		"team":               "Sudan Net Team",
		"aboutText":          "Munazzil — trial build v0.10 · Rights:",
		"visit":              "Visit site",
		"noResults":          "No matching downloads",
		"categories":         "Categories",
		"catAll":             "All downloads",
		"catDone":            "Completed",
		"catPending":         "Incomplete",
		"cat_archives":       "Archives",
		"cat_documents":      "Documents",
		"cat_music":          "Music",
		"cat_programs":       "Programs",
		"cat_video":          "Video",
		"cat_other":          "Other",
		"queues":             "Queues",
		"queueLabel":         "Queue:",
		"newQueueBtn":        "Create",
		"queueNameHint":      "New queue name",
		"catDirs":            "Folder per category",
		"catDirsHint":        "New downloads only - existing ones stay put",
		"queueMode":          "Queue without starting",
		"startQueue":         "Start queue",
		"stopQueue":          "Stop queue",
		"schedFrom":          "From",
		"schedTo":            "To",
		"schedApply":         "Apply schedule",
		"schedDaily":         "Repeat daily in this computer's timezone",
		"schedDailyBad":      "Daily repetition needs a start time",
		"schedDailyNext":     "Daily schedule in this computer's timezone",
		"queueConcurrent":    "Files at once (1-8)",
		"queueRetries":       "Retries (0-99)",
		"queueSave":          "Save limits",
		"queueLimitsHint":    "0 = unlimited retries · 30 seconds per failed file",
		"queueLimitsBad":     "Concurrent files: 1 to 8; retries: 0 to 99",
		"queueLimitsSaved":   "Limits saved for this queue",
		"queueLimitsSummary": "Saved limits: %d files at once · %d retries (0 unlimited)",
		"schedBad":           "Time format: 14:30",
		"clockHint":          "14:30",
		"schedStarts":        "starts",
		"schedStops":         "stops",
		"schedSep":           " · ",
		"queueEmpty":         "Queue empty",
		"addBtn":             "Download",
		"adding":             "Checking the link…",
		"infoTitle":          "Download file info",
		"infoProbing":        "Reading file info from the source…",
		"infoName":           "File name",
		"infoSize":           "Size",
		"infoSizeUnknown":    "Unknown size",
		"infoSaveTo":         "Save to",
		"infoSaveHint":       "Type any folder or drive path",
		"infoStartBtn":       "Start download",
		"infoLaterBtn":       "Download later",
		"pauseAll":           "Pause all",
		"resumeAll":          "Resume all",
		"pause":              "Pause",
		"resume":             "Resume",
		"remove":             "Remove",
		"openDir":            "Folder",
		"stRunning":          "Downloading",
		"stPaused":           "Paused",
		"stDone":             "Done",
		"stError":            "Error",
		"errNetwork":         "Could not reach the server. Check your connection and try again.",
		"errNotFound":        "File not found on the server (404). Check the link.",
		"errForbidden":       "The server refused access to the file (403).",
		"errDisk":            "Not enough disk space.",
		"errGeneric":         "Something went wrong while downloading. Try again.",
		"stQueued":           "Queued",
		"remaining":          "left",
		"unknown":            "unknown size",
		"empty":              "Paste a link above to start your first download\nParallel segments and resume after interruption",
		"footer":             "Sudan Net Team · © 2026 · Free and open source · No ads, no tracking",
		"lang":               "عربي",
		"settings":           "Settings",
		"darkMode":           "Dark mode",
		"menuTasks":          "Tasks",
		"menuDl":             "Downloads",
		"menuView":           "View",
		"menuHelp":           "Help",
		"mAddLink":           "Add new link",
		"mAddBatch":          "Add multiple links",
		"mAddClip":           "Add from clipboard",
		"mExit":              "Exit",
		"mHideCats":          "Hide categories",
		"mShowCats":          "Show categories",
		"addLinkTitle":       "Enter a new download address",
		"colFile":            "File",
		"colStatus":          "Status",
		"colSize":            "Size",
		"colProgress":        "Progress",
		"colSpeed":           "Speed",
		"cut":                "Cut",
		"copy":               "Copy",
		"selAll":             "Select all",
		"pasteEmpty":         "Clipboard is empty or holds no text",
		"clipNoURL":          "Clipboard holds no download link",
		"ok":                 "OK",
		"closeCats":          "Close",
		"mSchedRow":          "Schedule row",
	},
}

// UI holds all widget state for the main window.
type UI struct {
	links         linkListUI
	batchImported bool

	Th   *material.Theme
	Lang string
	Dark bool

	urlEd         widget.Editor
	addBtn        widget.Clickable
	langBtn       widget.Clickable
	pauseAll      widget.Clickable
	resumeAll     widget.Clickable
	settingsBtn   widget.Clickable
	darkSwitch    widget.Bool
	catDirsSwitch widget.Bool
	settingsOpen  bool
	aboutOpen     bool
	aboutClose    widget.Clickable
	aboutVisit    widget.Clickable
	aboutTag      struct{ identity byte }
	pal           palette
	settingsFile  string
	list          layout.List
	rows          map[string]*rowBtns

	// Top text menu bar (hover opens, like classic desktop managers).
	openMenu    int // -1 = none open
	titleClicks [4]widget.Clickable
	titleTags   [4]struct{ identity byte }
	scrimTag    struct{ identity byte }
	menuBtns    [4][7]widget.Clickable

	// Toolbar: the first button adds a link; the rest act on the
	// selected table row (selection model like the reference UI).
	tbAdd      widget.Clickable
	tbResume   widget.Clickable
	tbPause    widget.Clickable
	tbRemove   widget.Clickable
	tbRedl     widget.Clickable
	tbFolder   widget.Clickable
	checksum   checksumUI
	selectedID string
	lastSnap   []engine.Info

	// Collapsible category sidebar (X button + عرض menu toggle).
	catsHidden bool
	closeCats  widget.Clickable

	// Schedule/queue row: hidden by default so the table stays primary;
	// toggled from the التحميل menu (checkmark).
	schedVisible bool

	// Add-link dialog: focused field, clipboard prefill, right-click
	// context menu at the cursor, explicit clipboard-error feedback.
	addDlgOpen bool
	addCancel  widget.Clickable
	fieldCtx   component.ContextArea
	ctxPaste   widget.Clickable
	ctxCut     widget.Clickable
	ctxCopy    widget.Clickable
	ctxAll     widget.Clickable
	ctxDel     widget.Clickable
	dlgTag     struct{}
	clipAction int
	clipMsg    string
	dlgAdded   bool

	// File-info dialog (معلومات ملف التحميل): the probe reads the real
	// name/size from the source, then the user picks the destination
	// folder before starting or queueing — the reference add flow.
	infoOpen     bool
	infoName     widget.Editor
	infoDir      widget.Editor
	infoBrowse   widget.Clickable
	infoDirStr   string
	infoDirFill  bool
	infoStart    widget.Clickable
	infoLater    widget.Clickable
	infoCancel   widget.Clickable
	infoMu       sync.Mutex
	infoProbing  bool
	infoBusy     bool
	infoURL      string
	infoSize     int64
	infoErr      string
	infoNameStr  string
	infoNeedFill bool
	infoAdded    bool

	// Anchors recorded by menuBar for the menuOverlay layer.
	menuXPos   int
	menuBarH   int
	menuDDW    int
	menuWidths [4]int

	// OnExit is wired by main to close the window (خروج menu item).
	OnExit func()

	searchEd widget.Editor
	search   string

	catFilter string
	catBtns   map[string]*widget.Clickable

	batchOpen    bool
	batchEd      widget.Editor
	batchBtn     widget.Clickable
	batchGo      widget.Clickable
	batchClip    widget.Clickable
	batchCancel  widget.Clickable
	batchDir     widget.Editor
	batchBrowse  widget.Clickable
	batchDirStr  string
	batchDirFill bool
	clearDone    widget.Clickable

	limitEd    widget.Editor
	limitApply widget.Clickable
	LimitKBs   int

	linkBtn  widget.Clickable
	visitBtn widget.Clickable
	rootTag  struct{}

	queueMode       widget.Bool
	startQueue      widget.Clickable
	stopQueue       widget.Clickable
	startEd         widget.Editor
	stopEd          widget.Editor
	schedBtn        widget.Clickable
	schedErr        string
	schedDaily      widget.Bool
	concurrentEd    widget.Editor
	retriesEd       widget.Editor
	limitsSave      widget.Clickable
	concurrentMinus widget.Clickable
	concurrentPlus  widget.Clickable
	retriesMinus    widget.Clickable
	retriesPlus     widget.Clickable
	limitsQueue     string
	limitsMsg       string
	limitsBad       bool
	activeQueue     string
	newQueueEd      widget.Editor
	newQueueBtn     widget.Clickable
	queueClicks     map[string]*widget.Clickable
	queuesFake      []engine.QueueInfo // screenshot harness only
	queueRunning    bool
	queueCount      int

	addMu  sync.Mutex
	adding bool
	addErr string

	mgr *engine.Manager
	inv func()
}

type rowBtns struct {
	sel widget.Clickable
}

// Clipboard routing actions for the dialog's own tag (see handleClip).
const (
	clipNone = iota
	clipPrefill
	clipPaste
	clipAddFromClip
	clipBatchPaste
)

// New builds the UI with the embedded Cairo font.
func New(mgr *engine.Manager) (*UI, error) { return NewWithFont(cairoTTF, mgr) }

// NewWithFont builds the UI with an explicit font (testing).
func NewWithFont(fontTTF []byte, mgr *engine.Manager) (*UI, error) {
	face, err := opentype.Parse(fontTTF)
	if err != nil {
		return nil, err
	}
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection([]font.FontFace{
		{Font: font.Font{Typeface: "Cairo"}, Face: face},
	}))
	u := &UI{
		Th:   th,
		Lang: "ar",
		pal:  palLight,
		rows: map[string]*rowBtns{},
		list: layout.List{Axis: layout.Vertical},
		mgr:  mgr,
	}
	u.activeQueue = "main"
	u.openMenu = -1
	u.queueClicks = map[string]*widget.Clickable{}
	u.newQueueEd.SingleLine = true
	if mgr != nil {
		u.catDirsSwitch.Value = mgr.CategoryDirs()
	}
	u.urlEd.SingleLine = true
	u.startEd.SingleLine = true
	u.stopEd.SingleLine = true
	u.concurrentEd.SingleLine = true
	u.retriesEd.SingleLine = true
	return u, nil
}

// SetInvalidate registers a callback used to refresh the window after
// background events (e.g. a finished probe).
func (u *UI) SetInvalidate(f func()) { u.inv = f }

// SetURLForTest prefills the URL field (screenshot harness only).
func (u *UI) SetURLForTest(s string) { u.urlEd.SetText(s) }

// SetDarkForTest forces a palette (screenshot harness only).
func (u *UI) SetDarkForTest(dark bool) {
	u.Dark = dark
	u.darkSwitch.Value = dark
	if dark {
		u.pal = palDark
	} else {
		u.pal = palLight
	}
}

// OpenSettingsForTest opens the settings panel (screenshot harness only).
func (u *UI) OpenSettingsForTest() { u.settingsOpen = true }

// OpenInfoDialogForTest opens the file-info dialog with the given
// synthetic values (no network in the harness); the caller must label
// them synthetic in any shared render.
func (u *UI) OpenInfoDialogForTest(url, name, dir string, size int64) {
	u.infoOpen = true
	u.infoURL = url
	u.infoSize = size
	u.infoName.SetText(name)
	u.infoDir.SetText(dir)
}

// OpenAddDialogForTest opens the add-link dialog for visual harnesses.
func (u *UI) OpenAddDialogForTest() { u.addDlgOpen = true }

// OpenMenuForTest opens one of the top menus (0..3) for visual harnesses.
func (u *UI) OpenMenuForTest(i int) { u.openMenu = i }

// SelectRowForTest selects a download row for visual harnesses.
func (u *UI) SelectRowForTest(id string) { u.selectedID = id }

// SetCatsHiddenForTest hides the category sidebar for visual harnesses.
func (u *UI) SetCatsHiddenForTest(h bool) { u.catsHidden = h }

// SetSchedVisibleForTest shows the schedule row in the harness.
func (u *UI) SetSchedVisibleForTest(v bool) { u.schedVisible = v }

// OpenBatchForTest opens the batch-add dialog (screenshot harness).
func (u *UI) OpenBatchForTest() { u.batchOpen = true }

// SetSearchForTest seeds the search box (screenshot harness).
func (u *UI) SetSearchForTest(s string) { u.searchEd.SetText(s) }

// SetCategoryForTest selects a sidebar category (screenshot harness).
func (u *UI) SetCategoryForTest(c string) { u.catFilter = c }

// SudanNetURL is the team's home, opened by the clickable credit.
const SudanNetURL = "https://almoatn.yoo7.com"

// LoadSettings reads saved preferences (theme + speed limit) from the
// config dir. The pre-v0.7 theme.json is still honored.
func (u *UI) LoadSettings(dir string) {
	u.settingsFile = filepath.Join(dir, "settings.json")
	type settings struct {
		Dark     bool  `json:"dark"`
		LimitKBs int64 `json:"limit_kbs"`
	}
	var v settings
	b, err := os.ReadFile(u.settingsFile)
	if err == nil && json.Unmarshal(b, &v) == nil {
		if v.Dark {
			u.SetDarkForTest(true)
		}
		u.LimitKBs = int(v.LimitKBs)
	} else if b, err := os.ReadFile(filepath.Join(dir, "theme.json")); err == nil {
		var old struct {
			Dark bool `json:"dark"`
		}
		if json.Unmarshal(b, &old) == nil && old.Dark {
			u.SetDarkForTest(true)
		}
	}
	if u.LimitKBs > 0 {
		u.limitEd.SetText(strconv.Itoa(u.LimitKBs))
	}
}

// saveSettings persists the current choices; best effort.
func (u *UI) saveSettings() {
	if u.settingsFile == "" {
		return
	}
	b, _ := json.Marshal(struct {
		Dark     bool `json:"dark"`
		LimitKBs int  `json:"limit_kbs"`
	}{u.Dark, u.LimitKBs})
	_ = os.WriteFile(u.settingsFile, b, 0o644)
}

// ApplyRateLimit parses the settings field and applies it to the engine.
func (u *UI) ApplyRateLimit() {
	n, err := strconv.Atoi(strings.TrimSpace(u.limitEd.Text()))
	if err != nil || n < 0 {
		n = 0
		u.limitEd.SetText("0")
	}
	u.LimitKBs = n
	if u.mgr != nil {
		u.mgr.Limiter.SetRate(int64(n) * 1024)
	}
	u.saveSettings()
}

// openURL opens a web page in the system browser, best effort.
func openURL(link string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", link)
	case "darwin":
		cmd = exec.Command("open", link)
	default:
		cmd = exec.Command("xdg-open", link)
	}
	_ = cmd.Start()
}

// TrackSpeeds updates smoothed per-download speeds between frames.
func TrackSpeeds(prev, speeds map[string]int64, snap []engine.Info, dt float64) {
	if dt <= 0.01 {
		return
	}
	for _, in := range snap {
		s := int64(float64(in.Done-prev[in.ID]) / dt)
		if s < 0 || in.Status != engine.StatusRunning {
			s = 0
		}
		speeds[in.ID] = (speeds[in.ID] + s) / 2
		prev[in.ID] = in.Done
	}
}

// Layout renders the whole window from a snapshot.
func (u *UI) Layout(gtx layout.Context, snap []engine.Info, speeds map[string]int64) layout.Dimensions {
	rtl := u.Lang == "ar"
	paint.Fill(gtx.Ops, u.pal.bg)

	// Ctrl+F focuses the search box, matching the desktop managers this
	// program takes its ideas from. Best effort: needs verification on
	// real Windows (browser-only verification is not possible headless).
	for {
		ev, ok := gtx.Source.Event(key.Filter{Optional: key.ModCtrl, Name: "F"})
		if !ok {
			break
		}
		if _, ok := ev.(key.Event); ok {
			gtx.Execute(key.FocusCmd{Tag: &u.searchEd})
		}
	}
	event.Op(gtx.Ops, &u.rootTag)

	u.lastSnap = snap
	u.readClipboard(gtx)

	filtered := u.filterSnapshot(snap)
	body := layout.Flexed(1, u.listArea(rtl, filtered, speeds))
	if !u.catsHidden && gtx.Constraints.Max.X >= gtx.Dp(820) {
		body = layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
				layout.Rigid(u.sidebar(rtl, snap)),
				layout.Flexed(1, u.listArea(rtl, filtered, speeds)),
			)
		})
	}
	content := func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(u.menuBar(rtl)),
			layout.Rigid(u.toolbar(rtl)),
			layout.Rigid(u.settingsPanel(rtl)),
			layout.Rigid(u.queueRow(rtl)),
			body,
			layout.Rigid(u.footer),
		)
	}
	// Evaluate menu visibility after content processes this frame's input.
	// An early return based on last frame's openMenu loses the first hover.
	layers := []layout.StackChild{layout.Stacked(content), layout.Stacked(u.menuOverlay(rtl))}
	if u.batchOpen {
		layers = append(layers, layout.Expanded(u.batchOverlay(rtl)))
	}
	if u.addDlgOpen {
		layers = append(layers, layout.Expanded(u.addDialog(rtl)))
	}
	if u.infoOpen {
		layers = append(layers, layout.Expanded(u.infoDialog(rtl)))
	}
	if u.links.open {
		layers = append(layers, layout.Expanded(u.linkListDialog()))
	}
	if u.checksum.open {
		layers = append(layers, layout.Expanded(u.checksumDialog()))
	}
	if u.aboutOpen {
		layers = append(layers, layout.Stacked(u.aboutDialog()))
	}
	return layout.Stack{}.Layout(gtx, layers...)
}

// aboutDialog is a separate modal, not a shortcut to Settings.
func (u *UI) aboutDialog() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if u.aboutClose.Clicked(gtx) {
			u.aboutOpen = false
			gtx.Execute(op.InvalidateCmd{})
		}
		if u.aboutVisit.Clicked(gtx) {
			openURL(SudanNetURL)
		}
		for {
			ev, ok := gtx.Event(key.Filter{Name: key.NameEscape})
			if !ok {
				break
			}
			if e, ok := ev.(key.Event); ok && e.State == key.Press {
				u.aboutOpen = false
			}
		}
		for {
			_, ok := gtx.Event(pointer.Filter{Target: &u.aboutTag, Kinds: pointer.Press | pointer.Release | pointer.Move | pointer.Scroll})
			if !ok {
				break
			}
		}
		if !u.aboutOpen {
			return layout.Dimensions{}
		}
		return layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
				event.Op(gtx.Ops, &u.aboutTag)
				paint.Fill(gtx.Ops, color.NRGBA{A: 100})
				return layout.Dimensions{Size: gtx.Constraints.Max}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = gtx.Constraints.Max
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					w := min(gtx.Dp(420), gtx.Constraints.Max.X-gtx.Dp(32))
					gtx.Constraints.Min.X = w
					gtx.Constraints.Max.X = w
					return fillRounded(gtx, 6, u.pal.sep, func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(unit.Dp(1)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return fillRounded(gtx, 5, u.pal.card, func(gtx layout.Context) layout.Dimensions {
								return layout.UniformInset(unit.Dp(18)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									name, desc, version, license, close, site := "منزّل Munazzil", "مدير تنزيل مستقل من فريق سودان نت", "نسخة تجريبية v0.12", "مجاني ومفتوح المصدر - ترخيص MIT", "إغلاق", "زيارة سودان نت"
									if u.Lang != "ar" {
										name = "Munazzil"
										desc = "Independent download manager by Sudan Net"
										version = "Trial build v0.12"
										license = "Free and open source - MIT license"
										close = "Close"
										site = "Visit Sudan Net"
									}
									gap := func() layout.FlexChild { return layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout) }
									return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
										layout.Rigid(u.lbl(13, u.pal.muted, u.t("about"), u.align(), 1)), gap(),
										layout.Rigid(u.lbl(22, u.pal.text, name, text.Middle, 1)),
										layout.Rigid(u.lbl(12, u.pal.muted, version, text.Middle, 1)), gap(),
										layout.Rigid(u.lbl(13, u.pal.text, desc, u.align(), 2)),
										layout.Rigid(u.lbl(12, u.pal.muted, license, u.align(), 2)), gap(),
										layout.Rigid(u.smallBtn(&u.aboutVisit, site, u.pal.cardHi, u.pal.sky)),
										layout.Rigid(u.lbl(11, u.pal.muted, SudanNetURL, text.Start, 1)), gap(),
										layout.Rigid(u.smallBtn(&u.aboutClose, close, u.pal.accent, u.pal.onAccent)),
									)
								})
							})
						})
					})
				})
			}),
		)
	}
}

// readClipboard routes clipboard read responses that were requested with
// the dialog's own tag. Routing through our tag (not the editor's) lets us
// prefill the add dialog, report an empty or unreadable clipboard instead
// of failing silently, and add links straight from the clipboard.
func (u *UI) readClipboard(gtx layout.Context) {
	for {
		ev, ok := gtx.Source.Event(transfer.TargetFilter{Target: &u.dlgTag, Type: "application/text"})
		if !ok {
			break
		}
		de, ok := ev.(transfer.DataEvent)
		if !ok {
			continue
		}
		content, err := io.ReadAll(de.Open())
		if err != nil {
			content = nil
		}
		u.handleClip(strings.TrimSpace(string(content)))
	}
}

func (u *UI) handleClip(s string) {
	switch u.clipAction {
	case clipPrefill:
		if url := firstURL(s); url != "" {
			u.urlEd.SetText(url)
		}
	case clipPaste:
		if s == "" {
			u.clipMsg = u.t("pasteEmpty")
		} else {
			u.clipMsg = ""
			u.urlEd.Insert(s)
		}
	case clipAddFromClip:
		if url := firstURL(s); url != "" {
			u.clipMsg = ""
			// Same flow as the add dialog: probe first, then the
			// file-info dialog with the folder choice - no silent
			// immediate start on paste.
			u.startProbe(url)
		} else {
			u.clipMsg = u.t("clipNoURL")
		}
	case clipBatchPaste:
		if s != "" {
			u.batchEd.Insert(s + "\n")
		}
	}
	u.clipAction = clipNone
}

// firstURL returns the first http(s) token in s, or "".
func firstURL(s string) string {
	for _, tok := range strings.Fields(s) {
		if strings.HasPrefix(tok, "http://") || strings.HasPrefix(tok, "https://") {
			return tok
		}
	}
	return ""
}

// filterSnapshot applies the category sidebar and the search box.
func (u *UI) filterSnapshot(snap []engine.Info) []engine.Info {
	q := strings.ToLower(strings.TrimSpace(u.searchEd.Text()))
	var out []engine.Info
	for _, in := range snap {
		switch u.catFilter {
		case "":
		case "done":
			if in.Status != engine.StatusDone {
				continue
			}
		case "pending":
			if in.Status == engine.StatusDone {
				continue
			}
		default:
			if string(engine.Categorize(in.Filename)) != u.catFilter {
				continue
			}
		}
		if q != "" && !strings.Contains(strings.ToLower(in.Filename), q) {
			continue
		}
		out = append(out, in)
	}
	return out
}

var catDefs = []struct{ id, key string }{
	{"", "catAll"},
	{"done", "catDone"},
	{"pending", "catPending"},
	{"archives", "cat_archives"},
	{"documents", "cat_documents"},
	{"music", "cat_music"},
	{"programs", "cat_programs"},
	{"video", "cat_video"},
	{"other", "cat_other"},
}

// sidebar is the category panel, shown when the window is wide enough.
func (u *UI) sidebar(rtl bool, snap []engine.Info) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if u.catBtns == nil {
			u.catBtns = map[string]*widget.Clickable{}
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
		if u.closeCats.Clicked(gtx) {
			u.catsHidden = true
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
		for _, d := range catDefs {
			d := d
			btn := u.catBtns[d.id]
			if btn == nil {
				btn = &widget.Clickable{}
				u.catBtns[d.id] = btn
			}
			if btn.Clicked(gtx) {
				u.catFilter = d.id
			}
			items = append(items, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				selected := u.catFilter == d.id
				return material.Clickable(gtx, btn, func(gtx layout.Context) layout.Dimensions {
					bg := u.pal.card
					if selected {
						bg = u.pal.cardHi
					}
					return fillRounded(gtx, 6, bg, func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(gtx,
							func(gtx layout.Context) layout.Dimensions {
								lc := u.pal.text
								if selected {
									lc = u.pal.accent
								}
								lbl := layout.Rigid(u.lbl(12, lc, u.t(d.key), u.align(), 1))
								gap := layout.Flexed(1, layout.Spacer{}.Layout)
								cnt := layout.Rigid(u.lbl(11, u.pal.muted, fmt.Sprintf("%d", counts[d.id]), text.End, 1))
								kids := []layout.FlexChild{lbl, gap, cnt}
								if rtl {
									kids = reversed(kids)
								}
								return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
							})
					})
				})
			}))
		}
		gtx.Constraints.Min.X = gtx.Dp(150)
		gtx.Constraints.Max.X = gtx.Dp(190)
		return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(6), Left: unit.Dp(10), Right: unit.Dp(4)}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				return fillRounded(gtx, 10, u.pal.card, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(2), Left: unit.Dp(4), Right: unit.Dp(4)}.Layout(gtx,
						func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx, items...)
						})
				})
			})
	}
}

// searchBar is the Ctrl+F-reachable name filter under the add bar.
// batchOverlay is the multi-link dialog («إضافة جماعية»).
func (u *UI) batchOverlay(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if u.batchCancel.Clicked(gtx) {
			u.batchOpen = false
		}
		if u.batchClip.Clicked(gtx) {
			// Focus first: the editor's own shortcut/clipboard filters only
			// see events while it is focused.
			gtx.Execute(key.FocusCmd{Tag: &u.batchEd})
			u.clipAction = clipBatchPaste
			gtx.Execute(clipboard.ReadCmd{Tag: &u.dlgTag})
		}
		if u.batchGo.Clicked(gtx) {
			u.startBatchAdd()
		}
		u.infoMu.Lock()
		if u.batchDirFill {
			u.batchDir.SetText(u.batchDirStr)
			u.batchDirFill = false
		}
		u.infoMu.Unlock()
		if u.batchBrowse.Clicked(gtx) {
			start := strings.TrimSpace(u.batchDir.Text())
			go func() {
				dir, err := pickFolder(start)
				if err != nil || dir == "" {
					return
				}
				u.infoMu.Lock()
				u.batchDirStr = dir
				u.batchDirFill = true
				u.infoMu.Unlock()
				if u.inv != nil {
					u.inv()
				}
			}()
		}
		return layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				defer clip.Rect(image.Rectangle{Max: gtx.Constraints.Max}).Push(gtx.Ops).Pop()
				paint.Fill(gtx.Ops, color.NRGBA{A: 110})
				return layout.Dimensions{Size: gtx.Constraints.Max}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				// Center positions within the child's own reported size, and
				// Stack clears Min for Stacked children, so restore the full
				// area as Min for real centering.
				gtx.Constraints.Min = gtx.Constraints.Max
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Dp(420)
					gtx.Constraints.Max.X = min(gtx.Constraints.Max.X-gtx.Dp(32), gtx.Dp(560))
					return fillRounded(gtx, 10, u.pal.card, func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(unit.Dp(14)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							edBox := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return fillRounded(gtx, 8, u.pal.bg, func(gtx layout.Context) layout.Dimensions {
									return layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										gtx.Constraints.Min.Y = gtx.Dp(150)
										e := material.Editor(u.Th, &u.batchEd, u.t("batchHint"))
										e.Color = u.pal.text
										e.HintColor = u.pal.muted
										e.TextSize = unit.Sp(13)
										return e.Layout(gtx)
									})
								})
							})
							kids := []layout.FlexChild{
								layout.Rigid(u.smallBtn(&u.batchGo, u.t("addAll"), u.pal.accent, u.pal.onAccent)),
								layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
								layout.Rigid(u.smallBtn(&u.batchClip, u.t("fromClip"), u.pal.cardHi, u.pal.text)),
								layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
								layout.Rigid(u.smallBtn(&u.batchCancel, u.t("cancel"), u.pal.cardHi, u.pal.text)),
							}
							if rtl {
								kids = reversed(kids)
							}
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(u.lbl(14, u.pal.text, u.t("batchTitle"), u.align(), 1)),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									if !u.batchImported {
										return layout.Dimensions{}
									}
									gtx.Constraints.Min.X = gtx.Constraints.Max.X
									return u.lbl(11, u.pal.muted, u.checkText("روابط مستوردة: إضافة الكل تجلب معلومات الملفات وتضيفها دون بدء. لن تُستعاد أجزاء تنزيل أو إعدادات.", "Imported links: Add all fetches file information and adds without starting. No partial downloads or settings are restored."), u.align(), 3)(gtx)
								}),
								layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
								edBox,
								layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
											return fillRounded(gtx, 8, u.pal.bg, func(gtx layout.Context) layout.Dimensions {
												return layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
													e := material.Editor(u.Th, &u.batchDir, u.t("infoSaveHint"))
													e.Color = u.pal.text
													e.HintColor = u.pal.muted
													e.TextSize = unit.Sp(12)
													return e.Layout(gtx)
												})
											})
										}),
										layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
										layout.Rigid(u.smallBtn(&u.batchBrowse, "…", u.pal.cardHi, u.pal.text)),
									)
								}),
								layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
								}),
							)
						})
					})
				})
			}),
		)
	}
}

// openAddDialog opens the add-link dialog: the field takes focus (so
// Ctrl+V works immediately) and a clipboard link prefills it, matching the
// reference add dialog.
func (u *UI) openAddDialog(gtx layout.Context) {
	u.addDlgOpen = true
	u.clipMsg = ""
	u.clipAction = clipPrefill
	gtx.Execute(key.FocusCmd{Tag: &u.urlEd})
	gtx.Execute(clipboard.ReadCmd{Tag: &u.dlgTag})
}

// addDialog is the modal «إدخال رابط جديد للتحميل» dialog: focused address
// field with a right-click context menu at the cursor, queue toggle, and
// تنزيل/إلغاء actions.
func (u *UI) addDialog(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if u.addCancel.Clicked(gtx) {
			u.addDlgOpen = false
		}
		u.addMu.Lock()
		adding, addErr := u.adding, u.addErr
		u.addMu.Unlock()
		if u.dlgAdded && !adding && addErr == "" {
			u.addDlgOpen = false
			u.dlgAdded = false
			u.urlEd.SetText("")
		}
		if u.addBtn.Clicked(gtx) {
			if u.queueMode.Value {
				// Queue-without-start skips the info dialog: nothing
				// starts, and the folder can be picked when it starts.
				u.startAdd(u.urlEd.Text())
				u.dlgAdded = true
			} else {
				u.addDlgOpen = false
				u.startProbe(u.urlEd.Text())
			}
		}
		// On Windows, use an actual OS popup, not the custom Gio menu.
		u.fieldCtx.Update(gtx)
		if u.fieldCtx.Activated() {
			gtx.Execute(key.FocusCmd{Tag: &u.urlEd})
			if cmd, native := nativeTextMenu(u.Lang == "ar", u.urlEd.SelectedText() != "", u.urlEd.Text() != ""); native {
				u.traceMenu(fmt.Sprintf("native popup result=%d", cmd))
				u.fieldCtx.Dismiss()
				u.runTextCommand(gtx, cmd)
			}
		}
		if u.ctxPaste.Clicked(gtx) {
			u.runTextCommand(gtx, textPaste)
		}
		if u.ctxCut.Clicked(gtx) {
			u.runTextCommand(gtx, textCut)
		}
		if u.ctxCopy.Clicked(gtx) {
			u.runTextCommand(gtx, textCopy)
		}
		if u.ctxAll.Clicked(gtx) {
			u.runTextCommand(gtx, textSelectAll)
		}
		if u.ctxDel.Clicked(gtx) {
			u.runTextCommand(gtx, textDelete)
		}

		btnLabel := u.t("addBtn")
		if adding {
			btnLabel = u.t("adding")
		}
		return layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				defer clip.Rect(image.Rectangle{Max: gtx.Constraints.Max}).Push(gtx.Ops).Pop()
				paint.Fill(gtx.Ops, color.NRGBA{A: 110})
				return layout.Dimensions{Size: gtx.Constraints.Max}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = gtx.Constraints.Max
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Dp(420)
					gtx.Constraints.Max.X = min(gtx.Constraints.Max.X-gtx.Dp(32), gtx.Dp(560))
					return fillRounded(gtx, 10, u.pal.card, func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(unit.Dp(14)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							field := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min.X = gtx.Constraints.Max.X
								var edDims layout.Dimensions
								return layout.Stack{}.Layout(gtx,
									layout.Stacked(func(gtx layout.Context) layout.Dimensions {
										edDims = fillRounded(gtx, 8, u.pal.bg, func(gtx layout.Context) layout.Dimensions {
											return layout.UniformInset(unit.Dp(10)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
												e := material.Editor(u.Th, &u.urlEd, u.t("addHint"))
												e.Color = u.pal.text
												e.HintColor = u.pal.muted
												e.TextSize = unit.Sp(14)
												return e.Layout(gtx)
											})
										})
										return edDims
									}),
									// ContextArea must be Stacked AFTER the
									// editor: layout.Stack always puts Expanded
									// children at the bottom, so as Expanded it
									// sat under the editor and never received
									// the right-click (real mouse-paste bug).
									// Its area must equal the editor's real
									// size, not Constraints.Max, or the stack
									// inflates and the menu position shifts.
									layout.Stacked(func(gtx layout.Context) layout.Dimensions {
										gtx.Constraints.Min = edDims.Size
										return u.fieldCtx.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
											return u.ctxMenu(gtx)
										})
									}),
								)
							})
							msg := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if u.clipMsg == "" {
									return layout.Dimensions{}
								}
								return layout.Inset{Top: unit.Dp(4)}.Layout(gtx, u.lbl(11, u.pal.red, u.clipMsg, u.align(), 2))
							})
							errL := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if addErr == "" {
									return layout.Dimensions{}
								}
								return layout.Inset{Top: unit.Dp(4)}.Layout(gtx, u.lbl(11, u.pal.red, addErr, u.align(), 2))
							})
							cb := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								c := material.CheckBox(u.Th, &u.queueMode, u.t("queueMode"))
								c.Color = u.pal.text
								c.IconColor = u.pal.text
								return c.Layout(gtx)
							})
							kids := []layout.FlexChild{
								layout.Rigid(u.smallBtn(&u.addBtn, btnLabel, u.pal.accent, u.pal.onAccent)),
								layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
								layout.Rigid(u.smallBtn(&u.addCancel, u.t("cancel"), u.pal.cardHi, u.pal.text)),
							}
							if rtl {
								kids = reversed(kids)
							}
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(u.lbl(14, u.pal.text, u.t("addLinkTitle"), u.align(), 1)),
								layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
								field,
								msg,
								errL,
								layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
								cb,
								layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
								}),
							)
						})
					})
				})
			}),
		)
	}
}

// startProbe opens the file-info dialog and probes the URL; the real
// name/size fill in when the source answers (unknown size stays unknown).
func (u *UI) startProbe(raw string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return
	}
	u.infoMu.Lock()
	u.infoOpen = true
	u.infoProbing = true
	u.infoBusy = false
	u.infoURL = raw
	u.infoSize = -1
	u.infoErr = ""
	u.infoAdded = false
	u.infoNeedFill = false
	u.infoMu.Unlock()
	u.infoName.SetText("")
	u.infoDir.SetText(u.mgr.DownloadDir())
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		res, err := u.mgr.ProbeURL(ctx, raw)
		u.infoMu.Lock()
		u.infoProbing = false
		if err != nil {
			u.infoErr = err.Error()
		} else {
			u.infoSize = res.Size
			u.infoNameStr = res.Filename
			u.infoNeedFill = true
		}
		u.infoMu.Unlock()
		if u.inv != nil {
			u.inv()
		}
	}()
}

// infoAdd registers the download with the folder and name the user chose
// in the file-info dialog; startNow=false leaves it queued (التحميل لاحقاً).
func (u *UI) infoAdd(startNow bool) {
	u.infoMu.Lock()
	raw := u.infoURL
	u.infoBusy = true
	u.infoErr = ""
	u.infoMu.Unlock()
	name := strings.TrimSpace(u.infoName.Text())
	dir := strings.TrimSpace(u.infoDir.Text())
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		_, err := u.mgr.AddWithOptions(ctx, raw, dir, name, startNow)
		u.infoMu.Lock()
		u.infoBusy = false
		if err != nil {
			u.infoErr = err.Error()
		} else {
			u.infoAdded = true
		}
		u.infoMu.Unlock()
		if u.inv != nil {
			u.inv()
		}
	}()
}

// infoDialog is the modal «معلومات ملف التحميل» dialog: real name and size
// from the source probe, editable destination folder (any drive path), and
// start/later/cancel actions — the reference add flow.
func (u *UI) infoDialog(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		u.infoMu.Lock()
		probing, busy := u.infoProbing, u.infoBusy
		size, iurl, ierr, added := u.infoSize, u.infoURL, u.infoErr, u.infoAdded
		if u.infoNeedFill {
			u.infoName.SetText(u.infoNameStr)
			u.infoNeedFill = false
		}
		if u.infoDirFill {
			u.infoDir.SetText(u.infoDirStr)
			u.infoDirFill = false
		}
		u.infoMu.Unlock()
		if u.infoBrowse.Clicked(gtx) && !busy {
			start := strings.TrimSpace(u.infoDir.Text())
			go func() {
				dir, err := pickFolder(start)
				if err != nil || dir == "" {
					return // cancelled or unsupported: keep the typed path
				}
				u.infoMu.Lock()
				u.infoDirStr = dir
				u.infoDirFill = true
				u.infoMu.Unlock()
				if u.inv != nil {
					u.inv()
				}
			}()
		}
		if u.infoCancel.Clicked(gtx) {
			u.infoOpen = false
		}
		if added && !busy && ierr == "" {
			u.infoOpen = false
			u.urlEd.SetText("")
			u.infoMu.Lock()
			u.infoAdded = false
			u.infoMu.Unlock()
		}
		if !probing && !busy && ierr == "" {
			if u.infoStart.Clicked(gtx) {
				u.infoAdd(true)
			}
			if u.infoLater.Clicked(gtx) {
				u.infoAdd(false)
			}
		}
		sizeText := u.t("infoSizeUnknown")
		if size >= 0 {
			sizeText = humanBytes(size)
		}
		statusText := ""
		if probing {
			statusText = u.t("infoProbing")
		} else if busy {
			statusText = u.t("adding")
		}
		edit := func(ed *widget.Editor, hint string) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return fillRounded(gtx, 8, u.pal.bg, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(unit.Dp(10)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						e := material.Editor(u.Th, ed, hint)
						e.Color = u.pal.text
						e.HintColor = u.pal.muted
						e.TextSize = unit.Sp(13)
						return e.Layout(gtx)
					})
				})
			}
		}
		label := func(key string) layout.Widget {
			return u.lbl(12, u.pal.muted, u.t(key), u.align(), 1)
		}
		return layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				defer clip.Rect(image.Rectangle{Max: gtx.Constraints.Max}).Push(gtx.Ops).Pop()
				paint.Fill(gtx.Ops, color.NRGBA{A: 110})
				return layout.Dimensions{Size: gtx.Constraints.Max}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = gtx.Constraints.Max
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Dp(440)
					gtx.Constraints.Max.X = min(gtx.Constraints.Max.X-gtx.Dp(32), gtx.Dp(600))
					return fillRounded(gtx, 10, u.pal.card, func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(unit.Dp(14)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							urlRow := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min.X = gtx.Constraints.Max.X
								return u.lbl(11, u.pal.muted, iurl, u.align(), 2)(gtx)
							})
							status := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if statusText == "" {
									return layout.Dimensions{}
								}
								return layout.Inset{Top: unit.Dp(4)}.Layout(gtx, u.lbl(12, u.pal.accent, statusText, u.align(), 1))
							})
							sizeRow := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(8)}.Layout(gtx,
									u.lbl(13, u.pal.text, u.t("infoSize")+": "+sizeText, u.align(), 1))
							})
							errL := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if ierr == "" {
									return layout.Dimensions{}
								}
								return layout.Inset{Top: unit.Dp(4)}.Layout(gtx, u.lbl(11, u.pal.red, u.friendlyErr(ierr), u.align(), 2))
							})
							kids := []layout.FlexChild{
								layout.Rigid(u.smallBtn(&u.infoStart, u.t("infoStartBtn"), u.pal.accent, u.pal.onAccent)),
								layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
								layout.Rigid(u.smallBtn(&u.infoLater, u.t("infoLaterBtn"), u.pal.cardHi, u.pal.text)),
								layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
								layout.Rigid(u.smallBtn(&u.infoCancel, u.t("cancel"), u.pal.cardHi, u.pal.text)),
							}
							if rtl {
								kids = reversed(kids)
							}
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(u.lbl(14, u.pal.text, u.t("infoTitle"), u.align(), 1)),
								layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
								urlRow,
								status,
								layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
								layout.Rigid(label("infoName")),
								layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
								layout.Rigid(edit(&u.infoName, "")),
								layout.Rigid(layout.Spacer{Height: unit.Dp(6)}.Layout),
								sizeRow,
								layout.Rigid(label("infoSaveTo")),
								layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
										layout.Flexed(1, edit(&u.infoDir, u.t("infoSaveHint"))),
										layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
										layout.Rigid(u.smallBtn(&u.infoBrowse, "…", u.pal.cardHi, u.pal.text)),
									)
								}),
								errL,
								layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
								}),
							)
						})
					})
				})
			}),
		)
	}
}

const (
	textCancel = iota
	textUndo
	textCut
	textCopy
	textPaste
	textDelete
	textSelectAll
)

func (u *UI) runTextCommand(gtx layout.Context, cmd int) {
	gtx.Execute(key.FocusCmd{Tag: &u.urlEd})
	switch cmd {
	case textUndo:
		nativeUndo()
	case textPaste:
		u.clipAction = clipPaste
		gtx.Execute(clipboard.ReadCmd{Tag: &u.dlgTag})
	case textCut, textCopy:
		if selected := u.urlEd.SelectedText(); selected != "" {
			gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(selected))})
			if cmd == textCut {
				u.urlEd.Insert("")
			}
		}
	case textSelectAll:
		u.urlEd.SetCaret(0, utf8.RuneCountInString(u.urlEd.Text()))
	case textDelete:
		u.urlEd.Delete(1)
	}
	u.fieldCtx.Dismiss()
}

// ctxMenu is the field's right-click menu content, laid by the
// component.ContextArea at the cursor position.
func (u *UI) ctxMenu(gtx layout.Context) layout.Dimensions {
	items := []struct {
		btn *widget.Clickable
		key string
	}{
		{&u.ctxPaste, "paste"},
		{&u.ctxCut, "cut"},
		{&u.ctxCopy, "copy"},
		{&u.ctxAll, "selAll"},
		{&u.ctxDel, "remove"},
	}
	gtx.Constraints.Min.X = gtx.Dp(150)
	return fillRounded(gtx, 6, u.pal.cardHi, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(unit.Dp(1)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return fillRounded(gtx, 5, u.pal.card, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					var kids []layout.FlexChild
					for _, it := range items {
						it := it
						kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return material.Clickable(gtx, it.btn, func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx,
									u.lbl(13, u.pal.text, u.t(it.key), u.align(), 1))
							})
						}))
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
				})
			})
		})
	})
}

// queueRow holds the queue controls under the toolbar: the «queue without
// starting» toggle, the start/stop button and the schedule time fields.
func (u *UI) queueRow(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if !u.schedVisible {
			return layout.Dimensions{}
		}
		u.syncQueueLimits()
		if u.mgr != nil {
			if u.limitsSave.Clicked(gtx) {
				u.applyQueueLimits()
			}
			if u.startQueue.Clicked(gtx) {
				_ = u.mgr.StartQueue(u.activeQueue)
			}
			if u.stopQueue.Clicked(gtx) {
				u.mgr.StopQueue(u.activeQueue)
			}
			if u.schedBtn.Clicked(gtx) {
				u.applySchedule()
			}
		}
		qlabel := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if n := u.activeQueueName(); n != "" {
				return u.lbl(12, u.pal.muted, n, u.align(), 1)(gtx)
			}
			return layout.Dimensions{}
		})
		cb := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			c := material.CheckBox(u.Th, &u.queueMode, u.t("queueMode"))
			c.Color = u.pal.text
			c.IconColor = u.pal.text
			return c.Layout(gtx)
		})
		qb := layout.Rigid(u.queueButton())
		fromLbl := layout.Rigid(u.lbl(12, u.pal.muted, u.t("schedFrom"), u.align(), 1))
		startField := layout.Rigid(u.clockField(&u.startEd))
		toLbl := layout.Rigid(u.lbl(12, u.pal.muted, u.t("schedTo"), u.align(), 1))
		stopField := layout.Rigid(u.clockField(&u.stopEd))
		apply := layout.Rigid(u.smallBtn(&u.schedBtn, u.t("schedApply"), u.pal.cardHi, u.pal.text))
		gap := func(w unit.Dp) layout.FlexChild { return layout.Rigid(layout.Spacer{Width: w}.Layout) }
		kids := []layout.FlexChild{cb, gap(10), qlabel, gap(4), qb, gap(14), fromLbl, gap(4), startField, gap(6), toLbl, gap(4), stopField, gap(6), apply}
		if rtl {
			kids = reversed(kids)
		}
		row := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
		})
		infoLine := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			txt := u.schedLine()
			if txt == "" {
				return layout.Dimensions{}
			}
			return layout.Inset{Top: unit.Dp(2)}.Layout(gtx, u.lbl(11, u.pal.muted, txt, u.align(), 1))
		})
		errLine := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if u.schedErr == "" {
				return layout.Dimensions{}
			}
			return layout.Inset{Top: unit.Dp(2)}.Layout(gtx, u.lbl(11, u.pal.red, u.schedErr, u.align(), 1))
		})
		return layout.Inset{Top: unit.Dp(0), Bottom: unit.Dp(2), Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, row, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					c := material.CheckBox(u.Th, &u.schedDaily, u.t("schedDaily"))
					c.Color, c.IconColor = u.pal.text, u.pal.text
					return c.Layout(gtx)
				}), layout.Rigid(u.queueLimitsRow(rtl)), infoLine, errLine)
			})
	}
}

// activeQueueInfo returns saved values, not uncommitted editor text.
func (u *UI) activeQueueInfo() engine.QueueInfo {
	for _, q := range u.allQueues() {
		if q.ID == u.activeQueue {
			q.MaxConcurrent = max(q.MaxConcurrent, 1)
			return q
		}
	}
	return engine.QueueInfo{ID: u.activeQueue, MaxConcurrent: 1}
}

// Refresh only on a queue switch so layout never destroys an in-progress edit.
func (u *UI) syncQueueLimits() {
	if u.limitsQueue == u.activeQueue {
		return
	}
	q := u.activeQueueInfo()
	u.concurrentEd.SetText(strconv.Itoa(q.MaxConcurrent))
	u.retriesEd.SetText(strconv.Itoa(q.MaxRetries))
	u.limitsQueue = u.activeQueue
	u.schedDaily.Value = q.RepeatDaily
	u.limitsMsg = ""
	u.limitsBad = false
}

func queueNumber(s string) (int, error) {
	s = strings.Map(func(r rune) rune {
		if r >= '٠' && r <= '٩' {
			return '0' + r - '٠'
		}
		if r >= '۰' && r <= '۹' {
			return '0' + r - '۰'
		}
		return r
	}, strings.TrimSpace(s))
	// Do not silently accept signs, decimals, or missing values.
	if s == "" {
		return 0, fmt.Errorf("empty number")
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("invalid number")
		}
	}
	return strconv.Atoi(s)
}

func (u *UI) applyQueueLimits() {
	c, ce := queueNumber(u.concurrentEd.Text())
	r, re := queueNumber(u.retriesEd.Text())
	if ce != nil || re != nil || c < 1 || c > 8 || r < 0 || r > 99 {
		u.limitsMsg, u.limitsBad = u.t("queueLimitsBad"), true
		return
	}
	if u.mgr == nil {
		return
	}
	if err := u.mgr.ConfigureQueue(u.activeQueue, c, r); err != nil {
		u.limitsMsg, u.limitsBad = err.Error(), true
		return
	}
	u.limitsMsg, u.limitsBad = u.t("queueLimitsSaved"), false
}

func (u *UI) queueLimitsRow(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		kids := []layout.FlexChild{
			layout.Rigid(u.lbl(12, u.pal.muted, u.t("queueConcurrent"), u.align(), 1)),
			layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
			layout.Rigid(u.queueStepper(&u.concurrentEd, &u.concurrentMinus, &u.concurrentPlus, 1, 8)),
			layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
			layout.Rigid(u.lbl(12, u.pal.muted, u.t("queueRetries"), u.align(), 1)),
			layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
			layout.Rigid(u.queueStepper(&u.retriesEd, &u.retriesMinus, &u.retriesPlus, 0, 99)),
			layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
			layout.Rigid(u.smallBtn(&u.limitsSave, u.t("queueSave"), u.pal.cardHi, u.pal.text)),
		}
		if rtl {
			kids = reversed(kids)
		}
		return layout.Inset{Top: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx, kids...)
				}),
				layout.Rigid(u.lbl(11, u.pal.muted, u.t("queueLimitsHint"), u.align(), 1)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					q := u.activeQueueInfo()
					return u.lbl(11, u.pal.muted, fmt.Sprintf(u.t("queueLimitsSummary"), q.MaxConcurrent, q.MaxRetries), u.align(), 1)(gtx)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if u.limitsMsg == "" {
						return layout.Dimensions{}
					}
					col := u.pal.muted
					if u.limitsBad {
						col = u.pal.red
					}
					return u.lbl(11, col, u.limitsMsg, u.align(), 1)(gtx)
				}))
		})
	}
}

// adjustQueueNumber edits only the pending value. Saving remains explicit.
// Invalid typed text stays visible so a click cannot silently replace it.
func (u *UI) adjustQueueNumber(ed *widget.Editor, delta, lo, hi int) {
	n, err := queueNumber(ed.Text())
	if err != nil || n < lo || n > hi {
		u.limitsMsg, u.limitsBad = u.t("queueLimitsBad"), true
		return
	}
	n = max(lo, min(hi, n+delta))
	ed.SetText(strconv.Itoa(n))
	u.limitsMsg, u.limitsBad = "", false
}

func (u *UI) queueStepper(ed *widget.Editor, minus, plus *widget.Clickable, lo, hi int) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		for minus.Clicked(gtx) {
			u.adjustQueueNumber(ed, -1, lo, hi)
		}
		for plus.Clicked(gtx) {
			u.adjustQueueNumber(ed, 1, lo, hi)
		}
		button := func(c *widget.Clickable, label string) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(28), gtx.Dp(28)
				return u.smallBtn(c, label, u.pal.cardHi, u.pal.text)(gtx)
			}
		}
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(button(minus, "-")),
			layout.Rigid(u.numberField(ed)),
			layout.Rigid(button(plus, "+")))
	}
}

func (u *UI) numberField(ed *widget.Editor) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(42), gtx.Dp(48)
		return fillRounded(gtx, 6, u.pal.card, func(gtx layout.Context) layout.Dimensions {
			// Stack clears Min for its content. Restore the visible field
			// width so blank space focuses the editor too, not only glyphs.
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				e := material.Editor(u.Th, ed, "")
				e.Color, e.TextSize = u.pal.text, unit.Sp(12)
				return e.Layout(gtx)
			})
		})
	}
}

// clockField is a small HH:MM input for the schedule row.
func (u *UI) clockField(ed *widget.Editor) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Dp(52)
		gtx.Constraints.Max.X = gtx.Dp(64)
		return fillRounded(gtx, 6, u.pal.card, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4), Left: unit.Dp(6), Right: unit.Dp(6)}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					e := material.Editor(u.Th, ed, u.t("clockHint"))
					e.Color = u.pal.text
					e.HintColor = u.pal.muted
					e.TextSize = unit.Sp(12)
					return e.Layout(gtx)
				})
		})
	}
}

// applySchedule reads the two clock fields and arms the main queue. Empty
// fields clear the schedule; a set start or stop time also starts the queue
// (a future start waits for its time inside the engine).
func (u *UI) applySchedule() {
	if u.mgr == nil {
		return
	}
	sRaw, eRaw := strings.TrimSpace(u.startEd.Text()), strings.TrimSpace(u.stopEd.Text())
	now := time.Now()
	var startAt, stopAt *time.Time
	if sRaw != "" {
		hh, mm, ok := parseClock(sRaw)
		if !ok {
			u.schedErr = u.t("schedBad")
			return
		}
		t := nextClock(now, hh, mm)
		startAt = &t
	}
	if eRaw != "" {
		hh, mm, ok := parseClock(eRaw)
		if !ok {
			u.schedErr = u.t("schedBad")
			return
		}
		t := nextClock(now, hh, mm)
		if startAt != nil && !t.After(*startAt) {
			t = t.AddDate(0, 0, 1)
		}
		stopAt = &t
	}
	if u.schedDaily.Value && startAt == nil {
		u.schedErr = u.t("schedDailyBad")
		return
	}
	if err := u.mgr.ScheduleQueueDaily(u.activeQueue, startAt, stopAt, u.activeQueueInfo().MaxConcurrent, u.activeQueueInfo().MaxRetries, u.schedDaily.Value, "Local"); err != nil {
		u.schedErr = err.Error()
		return
	}
	u.schedErr = ""
	// Fields clear after applying so the hint can never be confused with
	// the active times; those show on the schedule line below the row.
	u.startEd.SetText("")
	u.stopEd.SetText("")
	if startAt != nil || stopAt != nil {
		_ = u.mgr.StartQueue(u.activeQueue)
	}
}

// allQueues lists queues from the manager, or the harness override.
func (u *UI) allQueues() []engine.QueueInfo {
	if u.queuesFake != nil {
		return u.queuesFake
	}
	if u.mgr == nil {
		return nil
	}
	return u.mgr.Queues()
}

// SetQueuesForTest overrides the queue list (screenshot harness only).
func (u *UI) SetQueuesForTest(qs []engine.QueueInfo) { u.queuesFake = qs }

// activeQueueName resolves the active queue's display name.
func (u *UI) activeQueueName() string {
	for _, q := range u.allQueues() {
		if q.ID == u.activeQueue {
			return q.Name
		}
	}
	return ""
}

// schedLine renders the queue's armed schedule with the actual resolved
// dates, so a past time rolling to tomorrow is visible, never silent.
// Times are the local time of the machine running the program.
func (u *UI) schedLine() string {
	var sAt, eAt *time.Time
	for _, q := range u.allQueues() {
		if q.ID != u.activeQueue {
			continue
		}
		if q.StartAt != nil {
			sAt = q.StartAt
		}
		if q.StopAt != nil {
			eAt = q.StopAt
		}
	}
	var parts []string
	if u.activeQueueInfo().RepeatDaily {
		parts = append(parts, u.t("schedDailyNext"))
	}
	if sAt != nil {
		parts = append(parts, u.t("schedStarts")+" "+u.clockLabel(*sAt))
	}
	if eAt != nil {
		parts = append(parts, u.t("schedStops")+" "+u.clockLabel(*eAt))
	}
	return strings.Join(parts, u.t("schedSep"))
}

var arDays = []string{"الأحد", "الاثنين", "الثلاثاء", "الأربعاء", "الخميس", "الجمعة", "السبت"}
var enDays = []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}

// clockLabel formats a resolved schedule moment: weekday, date and time.
func (u *UI) clockLabel(t time.Time) string {
	days := arDays
	if u.Lang == "en" {
		days = enDays
	}
	return fmt.Sprintf("%s %02d/%02d %02d:%02d", days[int(t.Weekday())], t.Day(), int(t.Month()), t.Hour(), t.Minute())
}

// parseClock reads "HH:MM" (24-hour). Single digits are allowed.
func parseClock(s string) (hh, mm int, ok bool) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 2 || len(parts[0]) == 0 || len(parts[0]) > 2 || len(parts[1]) != 2 {
		return 0, 0, false
	}
	for _, p := range parts {
		for _, r := range p {
			if r < '0' || r > '9' {
				return 0, 0, false
			}
		}
	}
	fmt.Sscanf(parts[0], "%d", &hh)
	fmt.Sscanf(parts[1], "%d", &mm)
	if hh > 23 || mm > 59 {
		return 0, 0, false
	}
	return hh, mm, true
}

// nextClock returns today's hh:mm, or tomorrow's when that time has passed.
func nextClock(now time.Time, hh, mm int) time.Time {
	t := time.Date(now.Year(), now.Month(), now.Day(), hh, mm, 0, 0, now.Location())
	if !t.After(now) {
		t = t.AddDate(0, 0, 1)
	}
	return t
}

// startBatchAdd queues every non-empty line of the batch editor.
func (u *UI) startBatchAdd() {
	raw := u.batchEd.Text()
	autostart := !u.queueMode.Value && !u.batchImported
	u.batchImported = false
	dir := strings.TrimSpace(u.batchDir.Text())
	u.batchEd.SetText("")
	u.batchOpen = false
	if u.mgr == nil {
		return
	}
	var urls []string
	for _, ln := range strings.Split(raw, "\n") {
		if ln = strings.TrimSpace(ln); ln != "" {
			urls = append(urls, ln)
		}
	}
	if len(urls) == 0 {
		return
	}
	u.addMu.Lock()
	u.adding, u.addErr = true, ""
	u.addMu.Unlock()
	if u.inv != nil {
		u.inv()
	}
	go func() {
		var lastErr string
		for _, raw := range urls {
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			// Reviewed list + chosen destination: start now, or leave
			// queued when «queue without starting» is on.
			_, err := u.mgr.AddWithOptions(ctx, raw, dir, "", autostart)
			cancel()
			if err != nil {
				lastErr = err.Error()
			}
			if u.inv != nil {
				u.inv()
			}
		}
		u.addMu.Lock()
		u.adding, u.addErr = false, lastErr
		u.addMu.Unlock()
		if u.inv != nil {
			u.inv()
		}
	}()
}

// RenderTextTest draws strings large for shaping/bidi review (testing).
func (u *UI) RenderTextTest(gtx layout.Context, lines []string) layout.Dimensions {
	paint.Fill(gtx.Ops, u.pal.bg)
	l := layout.List{Axis: layout.Vertical}
	return l.Layout(gtx, len(lines), func(gtx layout.Context, i int) layout.Dimensions {
		return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx,
			u.lbl(24, u.pal.text, lines[i], text.Start, 1))
	})
}

// menuItemDef describes one dropdown entry; labels can be dynamic.
type menuItemDef struct {
	label   func(u *UI) string
	checked func(u *UI) bool
}

// menuDefs defines the four top menus. Every entry is wired to a real,
// working function of the program (runMenuItem).
func (u *UI) menuDefs() [4]struct {
	titleKey string
	items    []menuItemDef
} {
	type md = struct {
		titleKey string
		items    []menuItemDef
	}
	return [4]md{
		{"menuTasks", []menuItemDef{
			{label: func(u *UI) string { return u.t("mAddLink") }},
			{label: func(u *UI) string { return u.t("mAddBatch") }},
			{label: func(u *UI) string { return u.t("mAddClip") }},
			{label: func(u *UI) string { return u.t("settings") }},
			{label: func(u *UI) string { return u.t("mExit") }},
			{label: func(u *UI) string { return u.checkText("استيراد قائمة روابط", "Import link list") }},
			{label: func(u *UI) string { return u.checkText("تصدير قائمة روابط", "Export link list") }},
		}},
		{"menuDl", []menuItemDef{
			{label: func(u *UI) string { return u.t("resumeAll") }},
			{label: func(u *UI) string { return u.t("pauseAll") }},
			{label: func(u *UI) string { return u.t("clearDone") }},
			{label: func(u *UI) string {
				l := u.t("startQueue")
				if u.queueRunning {
					l = u.t("stopQueue")
				}
				if u.queueCount > 0 {
					l = fmt.Sprintf("%s · %d", l, u.queueCount)
				}
				return l
			}},
			{label: func(u *UI) string { return u.t("mSchedRow") }, checked: func(u *UI) bool { return u.schedVisible }},
			{label: func(u *UI) string { return u.checkText("التحقق من SHA-256", "Verify SHA-256") }},
		}},
		{"menuView", []menuItemDef{
			{label: func(u *UI) string {
				if u.catsHidden {
					return u.t("mShowCats")
				}
				return u.t("mHideCats")
			}},
			{label: func(u *UI) string { return u.t("darkMode") }, checked: func(u *UI) bool { return u.Dark }},
			{label: func(u *UI) string { return u.t("lang") }},
		}},
		{"menuHelp", []menuItemDef{
			{label: func(u *UI) string { return u.t("about") }},
		}},
	}
}

// runMenuItem executes menu i item j; every case calls an existing,
// working function.
func (u *UI) runMenuItem(gtx layout.Context, i, j int) {
	switch i {
	case 0: // المهام
		switch j {
		case 0:
			u.openAddDialog(gtx)
		case 1:
			u.batchImported = false
			u.batchOpen = true
			u.batchDir.SetText(u.mgr.DownloadDir())
		case 2:
			u.clipAction = clipAddFromClip
			gtx.Execute(clipboard.ReadCmd{Tag: &u.dlgTag})
		case 3:
			u.settingsOpen = !u.settingsOpen
		case 4:
			if u.OnExit != nil {
				u.OnExit()
			}
		case 5:
			u.openLinkList(false)
			u.focusLinkList(gtx)
		case 6:
			u.openLinkList(true)
		}
	case 1: // التحميل
		if u.mgr == nil {
			return
		}
		switch j {
		case 0:
			u.mgr.StartAll()
		case 1:
			u.mgr.PauseAll()
		case 2:
			// List rows only; the files on disk stay untouched.
			u.mgr.RemoveCompleted()
		case 3:
			if u.queueRunning {
				u.mgr.StopQueue(u.activeQueue)
			} else {
				_ = u.mgr.StartQueue(u.activeQueue)
			}
		case 4:
			u.schedVisible = !u.schedVisible
		case 5:
			u.openChecksum()
		}
	case 2: // عرض
		switch j {
		case 0:
			u.catsHidden = !u.catsHidden
		case 1:
			u.SetDarkForTest(!u.Dark)
		case 2:
			if u.Lang == "ar" {
				u.Lang = "en"
			} else {
				u.Lang = "ar"
			}
		}
	case 3: // تعليمات
		u.aboutOpen = true
	}
}

// traceMenu is opt-in diagnostic logging for Windows UI regression runs.
// It never records URLs, clipboard contents or user filenames.
func (u *UI) traceMenu(message string) {
	if path := os.Getenv("MUNAZZIL_UI_TRACE"); path != "" {
		if f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600); err == nil {
			fmt.Fprintln(f, message)
			f.Close()
		}
	}
}

// menuBar is the top text menu bar: hovering a title opens its dropdown
// (the behavior in the user's reference GIF); a click toggles it. Toolbar
// icons act on click only — the two never mix.
func (u *UI) menuBar(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		// Refresh the active queue's state (moved from the old header).
		u.queueRunning, u.queueCount = false, 0
		found := false
		for _, q := range u.allQueues() {
			if q.ID == u.activeQueue {
				found = true
				u.queueRunning = q.Running
				u.queueCount = q.Count
			}
		}
		if !found {
			u.activeQueue = "main"
		}

		for {
			ev, ok := gtx.Event(key.Filter{Name: key.NameEscape})
			if !ok {
				break
			}
			if e, ok := ev.(key.Event); ok && e.State == key.Press {
				if u.aboutOpen {
					u.aboutOpen = false
				}
				u.openMenu = -1
			}
		}

		defs := u.menuDefs()
		// One passive hit region handles all titles, including switching
		// between menus while a dropdown is already visible.
		for {
			ev, ok := gtx.Event(pointer.Filter{Target: &u.titleTags[0], Kinds: pointer.Move | pointer.Enter | pointer.Press})
			if !ok {
				break
			}
			if e, ok := ev.(pointer.Event); ok {
				u.traceMenu(fmt.Sprintf("title event=%v pos=%v widths=%v", e.Kind, e.Position, u.menuWidths))
				x := int(e.Position.X)
				for i, w := range u.menuWidths {
					if x >= 0 && x < w {
						u.openMenu = i
						gtx.Execute(op.InvalidateCmd{})
						break
					}
					x -= w
				}
			}
		}
		// Press on the suppression scrim dismisses the open menu.
		for {
			ev, ok := gtx.Source.Event(pointer.Filter{Target: &u.scrimTag, Kinds: pointer.Press})
			if !ok {
				break
			}
			if e, ok := ev.(pointer.Event); ok {
				u.traceMenu(fmt.Sprintf("dismiss event=%v pos=%v", e.Kind, e.Position))
				u.openMenu = -1
				gtx.Execute(op.InvalidateCmd{})
			}
		}
		for i := range defs {
			for j := range defs[i].items {
				if u.menuBtns[i][j].Clicked(gtx) {
					u.runMenuItem(gtx, i, j)
					u.openMenu = -1
					gtx.Execute(op.InvalidateCmd{})
				}
			}
		}

		// Measure titles (fake-ops pass) for row height and dropdown anchors.
		var widths [4]int
		barH := 0
		{
			var fake op.Ops
			real := gtx.Ops
			gtx.Ops = &fake
			gtx.Constraints.Min = image.Point{}
			for i := range defs {
				d := u.menuTitleLabel(gtx, u.t(defs[i].titleKey), false)
				widths[i] = d.Size.X
				if d.Size.Y > barH {
					barH = d.Size.Y
				}
			}
			gtx.Ops = real
		}

		// Display order: logical [المهام التحميل عرض تعليمات], anchored to
		// the left edge in both languages, matching the reference UI whose
		// Arabic menu bar starts with المهام at the far left.
		order := [4]int{0, 1, 2, 3}
		var kids []layout.FlexChild
		for _, i := range order {
			i := i
			kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				dims := u.menuTitleLabel(gtx, u.t(defs[i].titleKey), u.openMenu == i)

				return dims
			}))
		}
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		dims := layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				sz := image.Pt(gtx.Constraints.Max.X, barH)
				defer clip.Rect(image.Rectangle{Max: sz}).Push(gtx.Ops).Pop()
				paint.Fill(gtx.Ops, u.pal.card)
				return layout.Dimensions{Size: sz}
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				f := layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}
				return f.Layout(gtx, kids...)
			}),
		)

		u.menuWidths = widths
		{
			area := clip.Rect{Max: image.Pt(gtx.Constraints.Max.X, barH)}.Push(gtx.Ops)
			event.Op(gtx.Ops, &u.titleTags[0])
			area.Pop()
		}
		if u.openMenu >= 0 {
			// Anchors for the dropdown; the overlay layer (menuOverlay) does
			// the actual drawing on top of the whole window.
			u.menuDDW = gtx.Dp(unit.Dp(200))
			u.menuXPos = u.menuX(widths, u.openMenu, u.menuDDW, gtx.Constraints.Max.X, rtl)
			u.menuBarH = barH
		}
		return dims
	}
}

// menuOverlay draws the open menu's dropdown above the whole window: a
// transparent scrim dismisses on outside press, then the dropdown at the
// anchor recorded by menuBar.
func (u *UI) menuOverlay(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		defs := u.menuDefs()
		if u.openMenu < 0 {
			return layout.Dimensions{}
		}
		{
			// Leave menu titles interactive while a dropdown is open.
			off := op.Offset(image.Pt(0, u.menuBarH)).Push(gtx.Ops)
			area := clip.Rect{Max: image.Pt(gtx.Constraints.Max.X, gtx.Constraints.Max.Y-u.menuBarH)}.Push(gtx.Ops)
			event.Op(gtx.Ops, &u.scrimTag)
			area.Pop()
			off.Pop()
		}
		defer op.Offset(image.Pt(u.menuXPos, u.menuBarH)).Push(gtx.Ops).Pop()
		gtx.Constraints.Min = image.Point{}
		gtx.Constraints.Max.Y -= u.menuBarH
		u.menuDropdown(gtx, defs[u.openMenu].items, u.openMenu, u.menuDDW)
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}
}

// menuTitle renders one menu bar title with hover/open highlighting.
func (u *UI) menuTitle(gtx layout.Context, i int, label string, open bool) layout.Dimensions {
	return material.Clickable(gtx, &u.titleClicks[i], func(gtx layout.Context) layout.Dimensions {
		return u.menuTitleLabel(gtx, label, open)
	})
}

// Measurement must never lay out a live Clickable: doing so consumes
// input and changes its geometry a second time in the same frame.
func (u *UI) menuTitleLabel(gtx layout.Context, label string, open bool) layout.Dimensions {
	return layout.Inset{Top: unit.Dp(7), Bottom: unit.Dp(7), Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx,
		func(gtx layout.Context) layout.Dimensions {
			c := u.pal.text
			if open {
				c = u.pal.accent
			}
			return u.lbl(13, c, label, text.Middle, 1)(gtx)
		})
}

// measureMenu finds the dropdown width for a set of items (fake-ops pass).
// Unused: fake-ops measurement of material.Label returns the full offered
// width in the wasm harness, so the dropdown uses a fixed dp width instead.
func (u *UI) measureMenu(gtx layout.Context, items []menuItemDef) int {
	var fake op.Ops
	real := gtx.Ops
	gtx.Ops = &fake
	maxW := 0
	for _, it := range items {
		d := u.lbl(13, u.pal.text, it.label(u), text.Start, 1)(gtx)
		if d.Size.X > maxW {
			maxW = d.Size.X
		}
	}
	gtx.Ops = real
	maxW += gtx.Dp(56) // padding + checkmark space
	if min := gtx.Dp(170); maxW < min {
		maxW = min
	}
	return maxW
}

// menuX computes the dropdown's absolute x so it hugs its title and stays
// inside the window.
func (u *UI) menuX(widths [4]int, open, ddW, maxX int, rtl bool) int {
	// Titles lay from the left edge in order [0..3]; the dropdown's right
	// edge aligns with the open title's right edge (Arabic menus extend
	// left under the title, like the reference).
	x := 0
	for j := 0; j <= open; j++ {
		x += widths[j]
	}
	x -= ddW
	if x < 0 {
		x = 0
	}
	if x+ddW > maxX {
		x = maxX - ddW
	}
	return x
}

// menuDropdown renders the open menu's items as a palette-true column.
func (u *UI) menuDropdown(gtx layout.Context, items []menuItemDef, mi, width int) layout.Dimensions {
	gtx.Constraints.Min.X = width
	gtx.Constraints.Max.X = width
	return fillRounded(gtx, 6, u.pal.cardHi, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(unit.Dp(1)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return fillRounded(gtx, 5, u.pal.card, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(unit.Dp(4)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					var kids []layout.FlexChild
					for j := range items {
						j := j
						kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return material.Clickable(gtx, &u.menuBtns[mi][j], func(gtx layout.Context) layout.Dimensions {
								bg, fg := u.pal.card, u.pal.text
								if u.menuBtns[mi][j].Hovered() || u.menuBtns[mi][j].Pressed() {
									bg, fg = u.pal.sky, color.NRGBA{R: 255, G: 255, B: 255, A: 255}
								}
								pointer.CursorPointer.Add(gtx.Ops)
								return fillRounded(gtx, 3, bg, func(gtx layout.Context) layout.Dimensions {
									// Fill the dropdown width so the label's edge
									// alignment actually anchors the text (a
									// content-width label aligns nothing).
									gtx.Constraints.Min.X = gtx.Constraints.Max.X
									return layout.Inset{Top: unit.Dp(7), Bottom: unit.Dp(7), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx,
										func(gtx layout.Context) layout.Dimensions {
											mark := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												if items[j].checked != nil && items[j].checked(u) {
													return checkIcon(gtx, 12, u.pal.green)
												}
												s := gtx.Dp(unit.Dp(12))
												return layout.Dimensions{Size: image.Pt(s, s)}
											})
											gap := layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout)
											lbl := layout.Flexed(1, u.lbl(13, fg, items[j].label(u), u.align(), 1))
											// Arabic menus: check column hugs the
											// right edge, text right-aligned beside
											// it; English: mark left, text left.
											row := []layout.FlexChild{mark, gap, lbl}
											if u.Lang == "ar" {
												row = []layout.FlexChild{lbl, gap, mark}
											}
											return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, row...)
										})
								})
							})
						}))
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
				})
			})
		})
	})
}

// toolbar holds the click-only action buttons, first of them «إضافة رابط»
// like the reference UI; the rest act on the selected table row.
func (u *UI) toolbar(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if u.settingsBtn.Clicked(gtx) {
			u.settingsOpen = !u.settingsOpen
		}
		if u.tbAdd.Clicked(gtx) {
			u.openAddDialog(gtx)
		}
		if sel := u.selectedInfo(); sel != nil && u.mgr != nil {
			switch {
			case u.tbResume.Clicked(gtx):
				_ = u.mgr.Start(sel.ID)
			case u.tbPause.Clicked(gtx):
				u.mgr.Pause(sel.ID)
			case u.tbRemove.Clicked(gtx):
				// Removes the row and Munazzil's own part/state files; the
				// user's downloaded file on disk is never touched.
				u.mgr.Remove(sel.ID, true)
				u.selectedID = ""
			case u.tbRedl.Clicked(gtx):
				if sel.Status == engine.StatusDone {
					go func() { _, _ = u.mgr.ReDownload(context.Background(), sel.ID) }()
				}
			case u.tbFolder.Clicked(gtx):
				openDir(sel.Dir, sel.Filename, sel.Status == engine.StatusDone)
			}
		}
		gap := func(w unit.Dp) layout.FlexChild { return layout.Rigid(layout.Spacer{Width: w}.Layout) }
		kids := []layout.FlexChild{
			layout.Rigid(u.smallBtn(&u.tbAdd, u.t("mAddLink"), u.pal.accent, u.pal.onAccent)),
			gap(10),
			layout.Rigid(u.smallBtn(&u.tbResume, u.t("resume"), u.pal.cardHi, u.pal.text)),
			gap(6),
			layout.Rigid(u.smallBtn(&u.tbPause, u.t("pause"), u.pal.cardHi, u.pal.text)),
			gap(6),
			layout.Rigid(u.smallBtn(&u.tbFolder, u.t("openDir"), u.pal.cardHi, u.pal.text)),
			gap(6),
			layout.Rigid(u.smallBtn(&u.tbRedl, u.t("redownload"), u.pal.cardHi, u.pal.text)),
			gap(6),
			layout.Rigid(u.smallBtn(&u.tbRemove, u.t("remove"), u.pal.cardHi, u.pal.text)),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				// Compact search inside the toolbar (like the reference's
				// toolbar search box); Ctrl+F still focuses it.
				gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(240))
				return fillRounded(gtx, 8, u.pal.card, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: unit.Dp(3), Bottom: unit.Dp(3), Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(gtx,
						func(gtx layout.Context) layout.Dimensions {
							e := material.Editor(u.Th, &u.searchEd, u.t("searchHint"))
							e.Color = u.pal.text
							e.HintColor = u.pal.muted
							e.TextSize = unit.Sp(12)
							return e.Layout(gtx)
						})
				})
			}),
			gap(6),
			layout.Rigid(u.smallBtn(&u.settingsBtn, u.t("settings"), u.pal.cardHi, u.pal.text)),
		}
		if rtl {
			kids = reversed(kids)
		}
		return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(4), Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
			})
	}
}

// selectedInfo returns the snapshot row matching the current selection.
func (u *UI) selectedInfo() *engine.Info {
	for i := range u.lastSnap {
		if u.lastSnap[i].ID == u.selectedID {
			return &u.lastSnap[i]
		}
	}
	return nil
}

// queueButton is the single header control for the main queue: it starts
// a stopped queue and stops a running one, showing the item count.
func (u *UI) queueButton() layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		label := u.t("startQueue")
		btn := &u.startQueue
		bg, fg := u.pal.cardHi, u.pal.text
		if u.queueRunning {
			label = u.t("stopQueue")
			btn = &u.stopQueue
			bg, fg = u.pal.accent, u.pal.onAccent
		}
		if u.queueCount > 0 {
			label = fmt.Sprintf("%s · %d", label, u.queueCount)
		}
		return u.smallBtn(btn, label, bg, fg)(gtx)
	}
}

// settingsPanel holds the dark-mode switch, the speed limiter and the
// about section with the clickable team link.
func (u *UI) settingsPanel(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if !u.settingsOpen {
			return layout.Dimensions{}
		}
		if u.darkSwitch.Update(gtx) {
			u.SetDarkForTest(u.darkSwitch.Value)
			u.saveSettings()
		}
		if u.catDirsSwitch.Update(gtx) && u.mgr != nil {
			u.mgr.SetCategoryDirs(u.catDirsSwitch.Value)
		}
		if u.limitApply.Clicked(gtx) {
			u.ApplyRateLimit()
		}
		if u.visitBtn.Clicked(gtx) {
			openURL(SudanNetURL)
		}
		return layout.Inset{Left: unit.Dp(14), Right: unit.Dp(14), Bottom: unit.Dp(4)}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				return fillRounded(gtx, 8, u.pal.card, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						darkLbl := layout.Rigid(u.lbl(13, u.pal.text, u.t("darkMode"), u.align(), 1))
						gap := layout.Flexed(1, layout.Spacer{}.Layout)
						sw := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							s := material.Switch(u.Th, &u.darkSwitch, "")
							s.Color.Enabled = u.pal.accent
							s.Color.Disabled = u.pal.track
							return s.Layout(gtx)
						})
						darkKids := []layout.FlexChild{darkLbl, gap, sw}
						if rtl {
							darkKids = reversed(darkKids)
						}
						catLbl := layout.Rigid(u.lbl(13, u.pal.text, u.t("catDirs"), u.align(), 1))
						catGap := layout.Flexed(1, layout.Spacer{}.Layout)
						catSw := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							s := material.Switch(u.Th, &u.catDirsSwitch, "")
							s.Color.Enabled = u.pal.accent
							s.Color.Disabled = u.pal.track
							return s.Layout(gtx)
						})
						catKids := []layout.FlexChild{catLbl, catGap, catSw}
						if rtl {
							catKids = reversed(catKids)
						}
						catRow := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, catKids...)
						})
						catHint := layout.Rigid(u.lbl(11, u.pal.muted, u.t("catDirsHint"), u.align(), 1))
						queuesLbl := layout.Rigid(u.lbl(13, u.pal.text, u.t("queues"), u.align(), 1))
						queueRows := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							var kids []layout.FlexChild
							for _, q := range u.allQueues() {
								q := q
								clk := u.queueClicks[q.ID]
								if clk == nil {
									clk = &widget.Clickable{}
									u.queueClicks[q.ID] = clk
								}
								if clk.Clicked(gtx) {
									u.activeQueue = q.ID
								}
								label := q.Name
								if q.Count > 0 {
									label = fmt.Sprintf("%s · %d", q.Name, q.Count)
								}
								if q.Running {
									label += " •"
								}
								bg, fg := u.pal.cardHi, u.pal.text
								if q.ID == u.activeQueue {
									bg, fg = u.pal.accent, u.pal.onAccent
								}
								kids = append(kids, layout.Rigid(u.smallBtn(clk, label, bg, fg)), layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout))
							}
							newEd := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min.X = gtx.Dp(120)
								gtx.Constraints.Max.X = gtx.Dp(160)
								return fillRounded(gtx, 6, u.pal.bg, func(gtx layout.Context) layout.Dimensions {
									return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4), Left: unit.Dp(8), Right: unit.Dp(8)}.Layout(gtx,
										func(gtx layout.Context) layout.Dimensions {
											e := material.Editor(u.Th, &u.newQueueEd, u.t("queueNameHint"))
											e.Color = u.pal.text
											e.HintColor = u.pal.muted
											e.TextSize = unit.Sp(12)
											return e.Layout(gtx)
										})
								})
							})
							createBtn := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if u.newQueueBtn.Clicked(gtx) && u.mgr != nil {
									if _, err := u.mgr.CreateQueue(u.newQueueEd.Text()); err == nil {
										u.newQueueEd.SetText("")
									}
								}
								return u.smallBtn(&u.newQueueBtn, u.t("newQueueBtn"), u.pal.cardHi, u.pal.text)(gtx)
							})
							kids = append(kids, newEd, layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout), createBtn)
							if rtl {
								kids = reversed(kids)
							}
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
						})
						limitLbl := layout.Rigid(u.lbl(13, u.pal.text, u.t("speedLimit"), u.align(), 1))
						limitEd := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Dp(80)
							gtx.Constraints.Max.X = gtx.Dp(100)
							return fillRounded(gtx, 6, u.pal.bg, func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4), Left: unit.Dp(8), Right: unit.Dp(8)}.Layout(gtx,
									func(gtx layout.Context) layout.Dimensions {
										e := material.Editor(u.Th, &u.limitEd, "0")
										e.Color = u.pal.text
										e.HintColor = u.pal.muted
										e.TextSize = unit.Sp(12)
										return e.Layout(gtx)
									})
							})
						})
						limitBtn := layout.Rigid(u.smallBtn(&u.limitApply, u.t("apply"), u.pal.accent, u.pal.onAccent))
						limitHint := layout.Rigid(u.lbl(11, u.pal.muted, u.t("speedHint"), u.align(), 1))
						limGap := layout.Flexed(1, layout.Spacer{}.Layout)
						limitKids := []layout.FlexChild{limitLbl, layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout), limitEd, layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout), limitBtn, layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout), limitHint, limGap}
						if rtl {
							limitKids = reversed(limitKids)
						}
						aboutLbl := layout.Rigid(u.lbl(13, u.pal.text, u.t("about"), u.align(), 1))
						aboutTxt := layout.Rigid(u.lbl(11, u.pal.muted, u.t("aboutText")+" "+u.t("team"), u.align(), 1))
						visitBtn := layout.Rigid(u.smallBtn(&u.visitBtn, u.t("visit"), u.pal.cardHi, u.pal.text))
						aGap := layout.Flexed(1, layout.Spacer{}.Layout)
						aboutKids := []layout.FlexChild{aboutLbl, aGap, visitBtn}
						if rtl {
							aboutKids = reversed(aboutKids)
						}
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, darkKids...)
							}),
							catRow,
							catHint,
							queuesLbl,
							queueRows,
							layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, limitKids...)
							}),
							layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, aboutKids...)
							}),
							aboutTxt,
						)
					})
				})
			})
	}
}

// Column widths (dp) for the downloads table: file flexes, the rest fixed.
const (
	colStatusW   = 112
	colSizeW     = 120
	colProgressW = 64
	colSpeedW    = 84
)

// listArea renders downloads as a dense, readable table - file, status,
// size, progress and speed columns like the reference UI - instead of the
// old large cards. Rows are selected with a click; toolbar and التحميل
// menu actions operate on the selection.
func (u *UI) listArea(rtl bool, snap []engine.Info, speeds map[string]int64) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if len(snap) == 0 {
			return layout.Inset{Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					// Arabic center-aligned text needs the actual available paragraph
					// width, not a glyph-width box whose bidi origin can lie off-screen.
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return u.lbl(13, u.pal.muted, u.t("empty"), text.Middle, 3)(gtx)
				})
			})
		}
		return layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(2), Left: unit.Dp(8), Right: unit.Dp(8)}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(u.tableHeader(rtl)),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return u.list.Layout(gtx, len(snap), func(gtx layout.Context, i int) layout.Dimensions {
							in := snap[len(snap)-1-i] // newest on top
							return u.downloadRow(gtx, rtl, in, speeds)
						})
					}),
				)
			})
	}
}

// tableRow lays one table line of cells in the shared column widths;
// logical order is [file, status, size, progress, speed], flipped for RTL
// so the file column sits at the start (right) edge.
// rowH is the fixed table row height: uniform rows keep the vertical
// column rules unbroken, like the reference grid.
const rowH = unit.Dp(36)

func (u *UI) tableRowCells(gtx layout.Context, rtl bool, file, status, size, progress, speed layout.Widget) layout.Dimensions {
	cell := func(w unit.Dp, wd layout.Widget) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Dp(w)
			gtx.Constraints.Max.X = gtx.Dp(w)
			gtx.Constraints.Min.Y = gtx.Dp(rowH)
			gtx.Constraints.Max.Y = gtx.Dp(rowH)
			return layout.Inset{Left: unit.Dp(6), Right: unit.Dp(6)}.Layout(gtx, wd)
		})
	}
	fileCell := layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.Y = gtx.Dp(rowH)
		gtx.Constraints.Max.Y = gtx.Dp(rowH)
		return layout.Inset{Left: unit.Dp(6), Right: unit.Dp(6)}.Layout(gtx, file)
	})
	rule := func() layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			w, h := gtx.Dp(1), gtx.Dp(rowH)
			defer clip.Rect(image.Rectangle{Max: image.Pt(w, h)}).Push(gtx.Ops).Pop()
			paint.Fill(gtx.Ops, u.pal.sep)
			return layout.Dimensions{Size: image.Pt(w, h)}
		})
	}
	kids := []layout.FlexChild{
		fileCell,
		rule(),
		cell(colStatusW, status),
		rule(),
		cell(colSizeW, size),
		rule(),
		cell(colProgressW, progress),
		rule(),
		cell(colSpeedW, speed),
	}
	if rtl {
		kids = reversed(kids)
	}
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
}

// tableHeader is the fixed column header above the scrolling rows.
func (u *UI) tableHeader(rtl bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		h := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			lbl := func(key string) layout.Widget { return u.lbl(11, u.pal.text, u.t(key), u.align(), 1) }
			return u.tableRowCells(gtx, rtl, lbl("colFile"), lbl("colStatus"), lbl("colSize"), lbl("colProgress"), lbl("colSpeed"))
		})
		sep := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			h := gtx.Dp(1)
			defer clip.Rect(image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, h)}).Push(gtx.Ops).Pop()
			paint.Fill(gtx.Ops, u.pal.sep)
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, h)}
		})
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, h, sep)
	}
}

// friendlyErr maps raw engine errors (Go network strings, in English) to a
// short contained message in the UI language. The raw text overflowed the
// row and told the user nothing; the full error stays in the engine state.
func (u *UI) friendlyErr(raw string) string {
	l := strings.ToLower(raw)
	switch {
	case strings.Contains(l, "404"), strings.Contains(l, "not found"):
		return u.t("errNotFound")
	case strings.Contains(l, "403"), strings.Contains(l, "forbidden"):
		return u.t("errForbidden")
	case strings.Contains(l, "no space"), strings.Contains(l, "disk full"):
		return u.t("errDisk")
	case strings.Contains(l, "dial tcp"), strings.Contains(l, "connectex"),
		strings.Contains(l, "connection refused"), strings.Contains(l, "no such host"),
		strings.Contains(l, "timeout"), strings.Contains(l, "timed out"),
		strings.Contains(l, "deadline exceeded"),
		strings.Contains(l, "connection reset"), strings.Contains(l, "eof"):
		return u.t("errNetwork")
	default:
		return u.t("errGeneric")
	}
}

// tableRow renders one download as a dense selectable line.
func (u *UI) downloadRow(gtx layout.Context, rtl bool, in engine.Info, speeds map[string]int64) layout.Dimensions {
	b := u.btns(in.ID)
	if b.sel.Clicked(gtx) {
		u.selectedID = in.ID
	}
	st, stc := u.statusOf(in.Status)
	frac := float32(0)
	if in.Size > 0 {
		frac = float32(in.Done) / float32(in.Size)
	}
	if in.Status == engine.StatusDone {
		frac = 1
	}
	bar := u.pal.accent
	switch in.Status {
	case engine.StatusDone:
		bar = u.pal.green // owner preference: green on completion
	case engine.StatusError:
		bar = u.pal.red
	}
	size := u.t("unknown")
	if in.Size > 0 {
		size = fmt.Sprintf("%s / %s", humanBytes(in.Done), humanBytes(in.Size))
	}
	speed := "—"
	if in.Status == engine.StatusRunning && speeds[in.ID] > 0 {
		speed = humanBytes(speeds[in.ID]) + "/s"
	}
	selected := u.selectedID == in.ID
	row := material.Clickable(gtx, &b.sel, func(gtx layout.Context) layout.Dimensions {
		bg := u.pal.bg
		if selected {
			bg = u.pal.cardHi
		}
		return fillRounded(gtx, 4, bg, func(gtx layout.Context) layout.Dimensions {
			return u.tableRowCells(gtx, rtl,
				u.filenameLabel(rtl, in.Filename),
				func(gtx layout.Context) layout.Dimensions {
					// The label must not grab the whole cell width (that is
					// what pushed the dot onto its own line): cap it, then
					// lay dot and text on one horizontal line.
					dot := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Right: unit.Dp(5), Left: unit.Dp(2)}.Layout(gtx, circle(gtx.Dp(5), stc))
					})
					lbl := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = 0
						if m := gtx.Dp(colStatusW) - gtx.Dp(26); gtx.Constraints.Max.X > m {
							gtx.Constraints.Max.X = m
						}
						return u.lbl(11, stc, st, u.align(), 1)(gtx)
					})
					return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, dot, lbl)
				},
				u.lbl(11, u.pal.text, size, u.align(), 1),
				func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(u.lbl(11, u.pal.text, fmt.Sprintf("%d%%", int(frac*100)), u.align(), 1)),
						layout.Rigid(layout.Spacer{Height: unit.Dp(3)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.progress(gtx, frac, bar) }),
					)
				},
				u.lbl(11, u.pal.text, speed, u.align(), 1),
			)
		})
	})
	rule := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		h := gtx.Dp(1)
		defer clip.Rect(image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, h)}).Push(gtx.Ops).Pop()
		paint.Fill(gtx.Ops, u.pal.track)
		return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, h)}
	})
	if in.Status != engine.StatusError || in.Err == "" {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return row }), rule)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return row }),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(12), Right: unit.Dp(12), Bottom: unit.Dp(3)}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					// Record then clip to the cell: a long message must never
					// paint outside the row the way raw network errors did.
					m := op.Record(gtx.Ops)
					dims := u.lbl(10, u.pal.red, u.friendlyErr(in.Err), u.align(), 1)(gtx)
					c := m.Stop()
					max := dims.Size
					if max.X > gtx.Constraints.Max.X {
						max.X = gtx.Constraints.Max.X
					}
					if max.Y > gtx.Constraints.Max.Y {
						max.Y = gtx.Constraints.Max.Y
					}
					defer clip.Rect(image.Rectangle{Max: max}).Push(gtx.Ops).Pop()
					c.Add(gtx.Ops)
					return dims
				})
		}),
		rule,
	)
}

// Vector icons: the bundled Cairo font has no check/cross glyphs, so a
// font mark renders as an empty box; strokes always draw.
func xIcon(gtx layout.Context, dpd int, col color.NRGBA) layout.Dimensions {
	s := gtx.Dp(unit.Dp(dpd))
	var p clip.Path
	p.Begin(gtx.Ops)
	m := float32(s) * 0.24
	e := float32(s) - m
	p.MoveTo(f32.Pt(m, m))
	p.LineTo(f32.Pt(e, e))
	p.MoveTo(f32.Pt(e, m))
	p.LineTo(f32.Pt(m, e))
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: p.End(), Width: float32(s) * 0.13}.Op())
	return layout.Dimensions{Size: image.Pt(s, s)}
}

func checkIcon(gtx layout.Context, dpd int, col color.NRGBA) layout.Dimensions {
	s := gtx.Dp(unit.Dp(dpd))
	f := float32(s)
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(f*0.15, f*0.55))
	p.LineTo(f32.Pt(f*0.42, f*0.8))
	p.LineTo(f32.Pt(f*0.85, f*0.22))
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: p.End(), Width: f * 0.16}.Op())
	return layout.Dimensions{Size: image.Pt(s, s)}
}

func (u *UI) filenameLabel(rtl bool, name string) layout.Widget {
	// Arabic name with an extension: shape the two as separate labels so
	// no bidi reordering can jam them. Correct UAX#9 for "اسم.mp4" in an
	// RTL paragraph places the extension letters left of the name with
	// the dot BETWEEN them (visual: "mp4.اسم"), so the extension label
	// is its letters + a trailing dot, forced LTR, laid left of the name.
	base, ext := name, ""
	if rtl && startsArabic(name) {
		if i := strings.LastIndex(name, "."); i > 0 && i < len(name)-1 {
			base, ext = name[:i], name[i+1:]+"."
		}
	}
	return func(gtx layout.Context) layout.Dimensions {
		if ext == "" {
			lbl := u.lbl(14, u.pal.text, name, u.align(), 1)
			if rtl {
				return layout.E.Layout(gtx, lbl)
			}
			return layout.W.Layout(gtx, lbl)
		}
		return layout.E.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(u.ltrLabel(14, u.pal.text, ext)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = 0
					return u.lbl(14, u.pal.text, base, text.Start, 1)(gtx)
				}),
			)
		})
	}
}

func (u *UI) footer(gtx layout.Context) layout.Dimensions {
	// The first phrase («فريق سودان نت») is a clickable link to the team's
	// site, shown in the accent color.
	if u.linkBtn.Clicked(gtx) {
		openURL(SudanNetURL)
	}
	// Separate widgets per phrase, for the same bidi-jam reason as the
	// size line; layout.Center keeps the row horizontally centered.
	parts := strings.Split(u.t("footer"), " · ")
	return layout.UniformInset(unit.Dp(7)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		var kids []layout.FlexChild
		for i, p := range parts {
			p := p
			if i > 0 {
				kids = append(kids,
					layout.Rigid(layout.Spacer{Width: unit.Dp(5)}.Layout),
					layout.Rigid(u.lbl(10, u.pal.muted, "·", text.Start, 1)),
					layout.Rigid(layout.Spacer{Width: unit.Dp(5)}.Layout))
			}
			if i == 0 {
				kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return material.Clickable(gtx, &u.linkBtn, func(gtx layout.Context) layout.Dimensions {
						return u.lbl(10, u.pal.accent, p, text.Start, 1)(gtx)
					})
				}))
				continue
			}
			kids = append(kids, layout.Rigid(u.lbl(10, u.pal.muted, p, text.Start, 1)))
		}
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx, kids...)
		})
	})
}

// sizeParts returns the size/speed line as separate segments so each
// renders in its own direction with real spacing between them.
func (u *UI) sizeParts(in engine.Info, speeds map[string]int64) []string {
	var parts []string
	if in.Size > 0 {
		parts = append(parts, fmt.Sprintf("%s / %s", humanBytes(in.Done), humanBytes(in.Size)))
	} else {
		parts = append(parts, humanBytes(in.Done), u.t("unknown"))
	}
	if sp := speeds[in.ID]; in.Status == engine.StatusRunning && sp > 0 {
		parts = append(parts, humanBytes(sp)+"/s")
		if in.Size > 0 {
			eta := time.Duration((in.Size-in.Done)/sp) * time.Second
			parts = append(parts, u.t("remaining")+" "+formatDur(eta))
		}
	}
	return parts
}

func (u *UI) statusOf(st engine.Status) (string, color.NRGBA) {
	switch st {
	case engine.StatusRunning:
		return u.t("stRunning"), u.pal.sky
	case engine.StatusPaused:
		return u.t("stPaused"), u.pal.accent
	case engine.StatusDone:
		return u.t("stDone"), u.pal.green
	case engine.StatusError:
		return u.t("stError"), u.pal.red
	default:
		return u.t("stQueued"), u.pal.muted
	}
}

func (u *UI) startAdd(raw string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return
	}
	u.addMu.Lock()
	u.adding = true
	u.addErr = ""
	u.addMu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var err error
		if u.queueMode.Value {
			_, err = u.mgr.AddToQueueID(ctx, raw, u.activeQueue)
		} else {
			_, err = u.mgr.Add(ctx, raw)
		}
		u.addMu.Lock()
		u.adding = false
		if err != nil {
			u.addErr = err.Error()
		} else {
			u.urlEd.SetText("")
		}
		u.addMu.Unlock()
		if u.inv != nil {
			u.inv()
		}
	}()
}

func (u *UI) btns(id string) *rowBtns {
	b, ok := u.rows[id]
	if !ok {
		b = &rowBtns{}
		u.rows[id] = b
	}
	return b
}

func (u *UI) t(key string) string {
	if m, ok := tr[u.Lang]; ok {
		if s, ok := m[key]; ok {
			return s
		}
	}
	return key
}

func (u *UI) align() text.Alignment {
	if u.Lang == "ar" {
		return text.End
	}
	return text.Start
}

func (u *UI) lbl(sz unit.Sp, c color.NRGBA, s string, al text.Alignment, maxLines int) layout.Widget {
	rtlText := startsArabic(s)
	return func(gtx layout.Context) layout.Dimensions {
		if rtlText {
			// Paragraph direction follows the system locale, not the
			// text. Force RTL for Arabic-led strings or mixed text like
			// "أغاني 2026.mp3" jams at the script boundary; swap logical
			// alignment so Start/End keep pointing at the same edge.
			gtx.Locale.Direction = system.RTL
			if al == text.Start {
				al = text.End
			} else if al == text.End {
				al = text.Start
			}
		}
		if !rtlText {
			// Never inherit the ambient direction: in the Arabic UI it is
			// RTL, which flips leading/trailing neutrals in Latin strings
			// (".zip" becomes "zip."). Every label gets an explicit
			// paragraph direction.
			gtx.Locale.Direction = system.LTR
		}
		l := material.Label(u.Th, sz, s)
		l.Color = c
		l.Alignment = al
		l.MaxLines = maxLines
		return l.Layout(gtx)
	}
}

// startsArabic reports whether the first strong character is Arabic.
// ltrLabel shapes a string in an explicit LTR paragraph regardless of
// the UI language, for fragments that must render exactly as written.
func (u *UI) ltrLabel(sz unit.Sp, c color.NRGBA, s string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Locale.Direction = system.LTR
		l := material.Label(u.Th, sz, s)
		l.Color = c
		l.MaxLines = 1
		return l.Layout(gtx)
	}
}

func startsArabic(s string) bool {
	for _, r := range s {
		switch {
		case r >= 0x0600 && r <= 0x06FF || r >= 0xFB50 && r <= 0xFEFF:
			return true
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			return false
		}
	}
	return false
}

func (u *UI) smallBtn(b *widget.Clickable, s string, bg, fg color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		bs := material.Button(u.Th, b, s)
		if b.Hovered() || b.Pressed() {
			bg = u.pal.sky
			fg = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		}
		bs.Background = bg
		bs.Color = fg
		bs.TextSize = unit.Sp(12)
		bs.CornerRadius = unit.Dp(6)
		bs.Inset = layout.Inset{Top: unit.Dp(5), Bottom: unit.Dp(5), Left: unit.Dp(10), Right: unit.Dp(10)}
		return bs.Layout(gtx)
	}
}

// circle draws a small filled disc.
func circle(d int, c color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if d <= 0 {
			d = 1
		}
		paint.FillShape(gtx.Ops, c, clip.Ellipse(image.Rectangle{Max: image.Pt(d, d)}).Op(gtx.Ops))
		return layout.Dimensions{Size: image.Pt(d, d)}
	}
}

// progress draws the progress bar in c over a quiet track.
func (u *UI) progress(gtx layout.Context, frac float32, c color.NRGBA) layout.Dimensions {
	h := gtx.Dp(6)
	w := gtx.Constraints.Max.X
	if w <= 0 {
		w = 1
	}
	paint.FillShape(gtx.Ops, u.pal.track, clip.UniformRRect(image.Rect(0, 0, w, h), h/2).Op(gtx.Ops))
	fw := int(float32(w) * frac)
	if fw > 0 {
		paint.FillShape(gtx.Ops, c, clip.UniformRRect(image.Rect(0, 0, fw, h), h/2).Op(gtx.Ops))
	}
	return layout.Dimensions{Size: image.Pt(w, h)}
}

// fillRounded lays w out over a rounded background.
func fillRounded(gtx layout.Context, radius int, c color.NRGBA, w layout.Widget) layout.Dimensions {
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			// Fill the offered width; height follows the content. Stack
			// feeds Expanded children the content size as Min, so taking
			// Min.X here would shrink the background to the text.
			sz := gtx.Constraints.Min
			sz.X = gtx.Constraints.Max.X
			if sz.X <= 0 {
				sz.X = 1
			}
			if sz.Y <= 0 {
				sz.Y = 1
			}
			paint.FillShape(gtx.Ops, c, clip.UniformRRect(image.Rectangle{Max: sz}, gtx.Dp(unit.Dp(radius))).Op(gtx.Ops))
			return layout.Dimensions{Size: sz}
		}),
		layout.Stacked(w),
	)
}

func reversed(kids []layout.FlexChild) []layout.FlexChild {
	for i, j := 0, len(kids)-1; i < j; i, j = i+1, j-1 {
		kids[i], kids[j] = kids[j], kids[i]
	}
	return kids
}

func humanBytes(n int64) string {
	if n < 0 {
		return "؟"
	}
	const u = 1024
	switch {
	case n < u:
		return fmt.Sprintf("%d B", n)
	case n < u*u:
		return fmt.Sprintf("%.1f KB", float64(n)/u)
	case n < u*u*u:
		return fmt.Sprintf("%.1f MB", float64(n)/(u*u))
	default:
		return fmt.Sprintf("%.2f GB", float64(n)/(u*u*u))
	}
}

func formatDur(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	s := int(d.Round(time.Second).Seconds())
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, (s%3600)/60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// openDir reveals the file (or its folder) in the OS file manager.
func openDir(dir, name string, done bool) {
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
