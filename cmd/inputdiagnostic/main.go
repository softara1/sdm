//go:build windows && inputdiagnostic

package main

import (
	"gioui.org/app"
	"gioui.org/op"
	"gioui.org/unit"
	"munazzil/internal/inputdiagnostic"
	"munazzil/ui"
	"os"
	"time"
)

func main() {
	s, err := inputdiagnostic.Open()
	if err != nil {
		os.Exit(1)
	}
	u, err := ui.New(s.Manager)
	if err != nil {
		s.Close()
		os.Exit(1)
	}
	go func() {
		defer func() { s.Close(); os.Exit(0) }()
		w := new(app.Window)
		w.Option(app.Title("Munazzil - Input check only"), app.Size(unit.Dp(780), unit.Dp(500)), app.MinSize(unit.Dp(740), unit.Dp(460)))
		var ops op.Ops
		for {
			switch e := w.Event().(type) {
			case app.DestroyEvent:
				return
			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)
				if os.Getenv("MUNAZZIL_INPUTCHECK_LAYOUT") == "full" {
					u.SetSchedVisibleForTest(true)
					u.Layout(gtx, s.Manager.Snapshot(), nil)
				} else {
					u.LayoutInputDiagnostic(gtx)
				}
				u.WriteInputDiagnosticState(gtx, os.Getenv("MUNAZZIL_INPUTCHECK_STATE"))
				gtx.Execute(op.InvalidateCmd{At: time.Now().Add(100 * time.Millisecond)})
				e.Frame(gtx.Ops)
			}
		}
	}()
	app.Main()
}
