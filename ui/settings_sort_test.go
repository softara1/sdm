package ui

import (
	"munazzil/engine"
	"testing"
)

func TestSortChoicePersistsAcrossReload(t *testing.T) {
	dir := t.TempDir()
	u, err := New(nil)
	if err != nil {
		t.Fatal(err)
	}
	u.LoadSettings(dir)
	u.toggleListSort(sortName)
	u.toggleListSort(sortName) // same column again: descending

	u2, err := New(nil)
	if err != nil {
		t.Fatal(err)
	}
	u2.LoadSettings(dir)
	if u2.sorting.column != sortName || !u2.sorting.descending {
		t.Fatalf("sort not persisted: col=%d desc=%v", u2.sorting.column, u2.sorting.descending)
	}
}

func TestDoneSoundDefaultOnAndPersistsOff(t *testing.T) {
	dir := t.TempDir()
	u, err := New(nil)
	if err != nil {
		t.Fatal(err)
	}
	u.LoadSettings(dir)
	if !u.SoundDone {
		t.Fatal("completion sound should default on")
	}
	u.SoundDone = false
	u.doneSoundSwitch.Value = false
	u.saveSettings()

	u2, err := New(nil)
	if err != nil {
		t.Fatal(err)
	}
	u2.LoadSettings(dir)
	if u2.SoundDone {
		t.Fatal("muted completion sound not persisted")
	}
}

func TestCompletionSoundOncePerDownload(t *testing.T) {
	calls := 0
	old := playCompletionSound
	playCompletionSound = func() { calls++ }
	defer func() { playCompletionSound = old }()

	u, err := New(nil)
	if err != nil {
		t.Fatal(err)
	}
	u.notifyCompletions([]engine.Info{{ID: "a", Status: engine.StatusRunning}, {ID: "b", Status: engine.StatusRunning}})
	if calls != 0 {
		t.Fatalf("first sighting must stay silent, calls=%d", calls)
	}
	u.notifyCompletions([]engine.Info{{ID: "a", Status: engine.StatusDone}, {ID: "b", Status: engine.StatusRunning}})
	u.notifyCompletions([]engine.Info{{ID: "a", Status: engine.StatusDone}, {ID: "b", Status: engine.StatusRunning}}) // no repeat
	u.notifyCompletions([]engine.Info{{ID: "a", Status: engine.StatusDone}, {ID: "b", Status: engine.StatusDone}})
	if calls != 2 {
		t.Fatalf("calls=%d, want 2", calls)
	}
	u.SoundDone = false
	u.notifyCompletions([]engine.Info{{ID: "c", Status: engine.StatusRunning}})
	u.notifyCompletions([]engine.Info{{ID: "c", Status: engine.StatusDone}})
	if calls != 2 {
		t.Fatalf("muted completion beeped, calls=%d", calls)
	}
}
