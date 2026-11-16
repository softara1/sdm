//go:build windows && inputdiagnostic

package main

import (
	"gioui.org/app"
	"gioui.org/op"
	"gioui.org/unit"
	"munazzil/internal/inputdiagnostic"
	"munazzil/ui"
	"os"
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
		w.Option(app.Title("Munazzil - Input check only"), app.Size(unit.Dp(940), unit.Dp(540)), app.MinSize(unit.Dp(900), unit.Dp(520)))
		var ops op.Ops
		for {
			switch e := w.Event().(type) {
			case app.DestroyEvent:
				return
			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)
				u.LayoutInputDiagnostic(gtx)
				e.Frame(gtx.Ops)
			}
		}
	}()
	app.Main()
}
