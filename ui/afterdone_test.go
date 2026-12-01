package ui

import (
	"munazzil/engine"
	"testing"
)

func TestAfterDoneCyclesAndPersists(t *testing.T) {
	dir := t.TempDir()
	u, _ := New(nil)
	u.LoadSettings(dir)
	if u.AfterDone != "" && u.AfterDone != afterNone {
		t.Fatalf("default %q", u.AfterDone)
	}
	u.AfterDone = afterNone
	seen := map[string]bool{}
	for i := 0; i < 4; i++ {
		u.AfterDone = nextAfter(u.AfterDone)
		seen[u.AfterDone] = true
	}
	if len(seen) != 4 || u.AfterDone != afterNone {
		t.Fatalf("cycle broken: %v %q", seen, u.AfterDone)
	}
	u.AfterDone = afterFile
	u.saveSettings()
	u2, _ := New(nil)
	u2.LoadSettings(dir)
	if u2.AfterDone != afterFile {
		t.Fatalf("not persisted: %q", u2.AfterDone)
	}
}

func TestAfterDoneActions(t *testing.T) {
	var folders, files []string
	quits := 0
	of, oF, oq := runOpenFolder, runOpenFile, runQuitApp
	runOpenFolder = func(in engine.Info) { folders = append(folders, in.Filename) }
	runOpenFile = func(in engine.Info) { files = append(files, in.Filename) }
	runQuitApp = func() { quits++ }
	defer func() { runOpenFolder, runOpenFile, runQuitApp = of, oF, oq }()

	run := func(action string, steps ...[]engine.Info) {
		u, _ := New(nil)
		u.AfterDone = action
		for _, s := range steps {
			u.notifyCompletions(s)
		}
	}
	a := func(st engine.Status) engine.Info {
		return engine.Info{ID: "a", Filename: "a.bin", Dir: "d", Status: st}
	}
	b := func(st engine.Status) engine.Info {
		return engine.Info{ID: "b", Filename: "b.bin", Dir: "d", Status: st}
	}

	run(afterNone, []engine.Info{a(engine.StatusRunning)}, []engine.Info{a(engine.StatusDone)})
	if len(folders)+len(files)+quits != 0 {
		t.Fatal("none must do nothing")
	}
	run(afterFolder, []engine.Info{a(engine.StatusRunning)}, []engine.Info{a(engine.StatusDone)}, []engine.Info{a(engine.StatusDone)})
	if len(folders) != 1 || folders[0] != "a.bin" || len(files) != 0 || quits != 0 {
		t.Fatalf("folder: %v %v %d", folders, files, quits)
	}
	run(afterFile, []engine.Info{a(engine.StatusRunning)}, []engine.Info{a(engine.StatusDone)})
	if len(files) != 1 || files[0] != "a.bin" || len(folders) != 1 {
		t.Fatalf("file: %v %v", folders, files)
	}
	// Already finished at startup: no action.
	run(afterFile, []engine.Info{a(engine.StatusDone)}, []engine.Info{a(engine.StatusDone)})
	if len(files) != 1 {
		t.Fatal("startup-done item triggered action")
	}
	// Quit only after everything active has finished.
	run(afterQuit,
		[]engine.Info{a(engine.StatusRunning), b(engine.StatusRunning)},
		[]engine.Info{a(engine.StatusDone), b(engine.StatusRunning)})
	if quits != 0 {
		t.Fatal("quit fired while another download is running")
	}
	run(afterQuit,
		[]engine.Info{a(engine.StatusRunning), b(engine.StatusRunning)},
		[]engine.Info{a(engine.StatusDone), b(engine.StatusRunning)},
		[]engine.Info{a(engine.StatusDone), b(engine.StatusDone)})
	if quits != 1 {
		t.Fatalf("quits=%d, want 1", quits)
	}
}
