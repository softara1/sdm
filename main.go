// Munazzil (منزّل) — a free, open-source download manager.
// © Sudan Net Team (فريق سودان نت). Independent code, no ads, no tracking.
package main

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"gioui.org/app"
	"gioui.org/io/system"
	"gioui.org/op"
	"gioui.org/unit"

	"munazzil/engine"
	"munazzil/ui"
)

// extensionFiles is the browser extension, unpacked by the app on request.
//
//go:embed extension
var extensionFiles embed.FS

func main() {
	cfg, err := os.UserConfigDir()
	if err != nil {
		cfg = "."
	}
	cfgDir := filepath.Join(cfg, "Munazzil")
	startlogInit(cfgDir)
	defer func() {
		if r := recover(); r != nil {
			startlogCrash("main", r)
		}
	}()
	ensureSingleInstance()
	startlogStep("single-instance-ok")
	home, _ := os.UserHomeDir()
	mgr, err := engine.NewManager(cfgDir, filepath.Join(home, "Downloads"))
	if err != nil {
		startlogError("manager-init", err)
	}
	startlogStep("manager-ready")
	mgr.FirstRunFolders()
	mgr.ResumeInterrupted()
	u, err := ui.New(mgr)
	if err != nil {
		startlogError("ui-init", err)
	}
	startlogStep("ui-ready")
	u.LoadSettings(cfgDir)
	if sub, err := fs.Sub(extensionFiles, "extension"); err == nil {
		u.SetExtensionFS(sub)
	}
	u.SetPopupHost(func(p *ui.Popup) { go runPopupWindow(p, mgr) })
	u.SetPanelHost(func(kind string) { go runPanelWindow(u, kind) })
	u.EnableBridgeFirstRun()
	if v := os.Getenv("MNZ_DEMO_POPUP"); v != "" { // CI screenshots of the file-info dialog
		go func() {
			time.Sleep(3 * time.Second)
			u.OpenLinkPopup(v, "")
		}()
	}
	if os.Getenv("MUNAZZIL_OPEN_SETTINGS") == "1" {
		u.OpenSettingsForTest()
	}
	u.ApplyRateLimit()
	go func() {
		defer func() {
			if r := recover(); r != nil {
				startlogCrash("window-loop", r)
			}
		}()
		w := new(app.Window)
		ws, hs, mw, mh := fitWindowSize()
		w.Option(
			app.Title(ui.AppTitle),
			app.Decorated(false),
			app.Size(unit.Dp(ws), unit.Dp(hs)),
			app.MinSize(unit.Dp(mw), unit.Dp(mh)),
		)
		startlogStep("window-created")
		go ensureWindowFitsWorkArea(ui.AppTitle)
		if err := run(w, u, mgr); err != nil {
			startlogError("run", err)
		}
		startlogStep("exit-clean")
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window, u *ui.UI, mgr *engine.Manager) error {
	u.SetInvalidate(w.Invalidate)
	u.OnExit = func() { w.Perform(system.ActionClose) }
	go func() {
		for range time.Tick(250 * time.Millisecond) {
			w.Invalidate()
		}
	}()
	var ops op.Ops
	firstFrameLogged := false
	prev := map[string]int64{}
	speeds := map[string]int64{}
	prevT := time.Now()
	var tb ui.TitleBar
	for {
		switch e := w.Event().(type) {
		case app.ConfigEvent:
			tb.SetMaximized(e.Config.Mode == app.Maximized)
		case app.DestroyEvent:
			mgr.Close() // pause everything and flush state before exit
			return e.Err
		case app.FrameEvent:
			if !firstFrameLogged {
				firstFrameLogged = true
				startlogStep("first-frame")
			}
			gtx := app.NewContext(&ops, e)
			snap := mgr.Snapshot()
			now := time.Now()
			ui.TrackSpeeds(prev, speeds, snap, now.Sub(prevT).Seconds())
			prevT = now
			for _, a := range splitActions(u.LayoutWithBar(gtx, snap, speeds, &tb, ui.AppTitle)) {
				w.Perform(a)
			}
			e.Frame(gtx.Ops)
		}
	}
}

// runPopupWindow shows one small file-info/progress window (its own OS
// window) for a browser-sent download and returns when it closes.
func runPopupWindow(p *ui.Popup, mgr *engine.Manager) {
	defer func() {
		if r := recover(); r != nil {
			startlogCrash("popup-window", r)
		}
	}()
	w := new(app.Window)
	w.Option(
		app.Title(ui.PopupTitle),
		app.Decorated(false),
		app.Size(unit.Dp(560), unit.Dp(300)),
		app.MinSize(unit.Dp(480), unit.Dp(260)),
	)
	ui.RaisePopups()
	p.SetInvalidate(w.Invalidate)
	go func() {
		for range time.Tick(250 * time.Millisecond) {
			if p.Closed() {
				w.Perform(system.ActionClose)
				return
			}
			w.Invalidate()
		}
	}()
	var ops op.Ops
	var tb ui.TitleBar
	lastW, lastH := 560, 300
	var hwnd uintptr
	var homeX, homeY int32
	haveHome := false
	frames := 0
	demoMove := os.Getenv("MNZ_DEMO_POPUP_MOVE") == "1"
	startAt := time.Now()
	if demoMove {
		go func() { time.Sleep(11 * time.Second); w.Invalidate() }()
	}
	for {
		ev := w.Event()
		if h := winHandle(ev); h != 0 {
			hwnd = h
		}
		switch e := ev.(type) {
		case app.DestroyEvent:
			return
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			frames++
			// remember where the popup first appeared; a double click on
			// its title bar sends it back there, like IDM's panel
			if hwnd != 0 && !haveHome && frames == 6 {
				if x, y, ok := winRect(hwnd); ok {
					homeX, homeY, haveHome = x, y, true
				}
			}
			if demoMove && time.Since(startAt) > 10*time.Second && haveHome {
				demoMove = false
				winMove(hwnd, homeX, homeY+180) // screenshot harness: simulate a drag
			}
			if tb.DoubleClicked && haveHome {
				winMove(hwnd, homeX, homeY)
			}
			if ww, hh := p.WantSize(); ww != lastW || hh != lastH {
				lastW, lastH = ww, hh
				w.Option(app.Size(unit.Dp(ww), unit.Dp(hh)))
			}
			for _, a := range splitActions(p.LayoutWithBar(gtx, mgr.Snapshot(), &tb)) {
				w.Perform(a)
			}
			e.Frame(gtx.Ops)
		}
	}
}

// splitActions lists the single window actions set in a bit mask.
func splitActions(a system.Action) []system.Action {
	var out []system.Action
	for b := system.Action(1); a != 0; b <<= 1 {
		if a&b != 0 {
			out = append(out, b)
			a &^= b
		}
	}
	return out
}

// runPanelWindow shows the settings or scheduler dialog as its own window
// (draggable title bar, close X) and returns when it closes.
func runPanelWindow(u *ui.UI, kind string) {
	defer func() {
		if r := recover(); r != nil {
			startlogCrash("panel-window", r)
		}
		u.ClosePanel(kind)
	}()
	w := new(app.Window)
	w.Option(
		app.Title(u.PanelTitle(kind)),
		app.Decorated(false),
		app.Size(unit.Dp(600), unit.Dp(520)),
		app.MinSize(unit.Dp(460), unit.Dp(320)),
	)
	go func() {
		for range time.Tick(150 * time.Millisecond) {
			if !u.PanelOpen(kind) {
				w.Perform(system.ActionClose)
				return
			}
			w.Invalidate()
		}
	}()
	var ops op.Ops
	var tb ui.TitleBar
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			for _, a := range splitActions(u.LayoutPanelWindow(gtx, kind, &tb)) {
				w.Perform(a)
			}
			e.Frame(gtx.Ops)
		}
	}
}
