package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"munazzil/engine"
)

// What to do when a download finishes (IDM-style "after completion").
const (
	afterNone   = "none"
	afterFolder = "folder"
	afterFile   = "file"
	afterQuit   = "quit"
)

var afterOrder = []string{afterNone, afterFolder, afterFile, afterQuit}

func validAfter(s string) bool {
	for _, a := range afterOrder {
		if a == s {
			return true
		}
	}
	return false
}

func nextAfter(cur string) string {
	for i, a := range afterOrder {
		if a == cur {
			return afterOrder[(i+1)%len(afterOrder)]
		}
	}
	return afterNone
}

// Indirect so tests can observe the action without opening real windows.
var (
	runOpenFolder = func(in engine.Info) { openDir(in.Dir, in.Filename, true) }
	runOpenFile   = func(in engine.Info) { openPath(filepath.Join(in.Dir, in.Filename)) }
	runQuitApp    = func() { os.Exit(0) }
)

// openPath opens a file with its default application, best effort.
func openPath(p string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", p)
	case "darwin":
		cmd = exec.Command("open", p)
	default:
		cmd = exec.Command("xdg-open", p)
	}
	_ = cmd.Start()
}

// afterCompletion runs the chosen action for a download that just finished.
// Quit waits until nothing is running or queued any more.
func (u *UI) afterCompletion(done *engine.Info, snap []engine.Info) {
	switch u.AfterDone {
	case afterFolder:
		if done != nil {
			runOpenFolder(*done)
		}
	case afterFile:
		if done != nil {
			runOpenFile(*done)
		}
	case afterQuit:
		if done != nil {
			u.quitPending = true
		}
		if !u.quitPending {
			return
		}
		for _, in := range snap {
			if in.Status == engine.StatusRunning || in.Status == engine.StatusQueued {
				return
			}
		}
		u.quitPending = false
		if u.mgr != nil {
			u.mgr.Close()
		}
		runQuitApp()
	}
}
