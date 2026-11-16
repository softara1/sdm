package main

// Engine integration test against a local throttled Range server.
// Proves, without any UI: probe (HEAD + metadata), real byte progress,
// pause freezing mid-flight bytes, in-process resume, graceful close,
// restart-resume from on-disk state, and final sha256 integrity.
// Every assertion prints a line; any failure exits non-zero.

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"munazzil/engine"
)

func fail(format string, args ...any) {
	fmt.Printf("FAIL "+format+"\n", args...)
	os.Exit(1)
}

func only(m *engine.Manager) engine.Info {
	snap := m.Snapshot()
	if len(snap) != 1 {
		fail("snapshot has %d downloads, want 1", len(snap))
	}
	return snap[0]
}

func main() {
	if len(os.Args) != 4 {
		fmt.Println("usage: enginetest URL WANT_SIZE REF_SHA256")
		os.Exit(2)
	}
	rawurl := os.Args[1]
	wantSize, _ := strconv.ParseInt(os.Args[2], 10, 64)
	refHash := strings.ToUpper(os.Args[3])

	dir, err := os.MkdirTemp("", "mnz-engine")
	if err != nil {
		fail("tempdir: %v", err)
	}
	defer os.RemoveAll(dir)

	m, err := engine.NewManager(dir, dir)
	if err != nil {
		fail("manager: %v", err)
	}

	// 1. Probe: metadata from the source before any download.
	pctx, pcancel := context.WithTimeout(context.Background(), 45*time.Second)
	res, err := m.ProbeURL(pctx, rawurl)
	pcancel()
	if err != nil {
		fail("probe: %v", err)
	}
	fmt.Printf("PROBE size=%d resumable=%v file=%s\n", res.Size, res.Resumable, res.Filename)
	if res.Size != wantSize {
		fail("probe size %d, want %d", res.Size, wantSize)
	}
	if !res.Resumable {
		fail("probe: server not reported resumable")
	}
	if res.Filename != "file.bin" {
		fail("probe filename %q, want file.bin", res.Filename)
	}
	fmt.Println("PROBE_OK")

	// 2. Add + start, wait for real bytes past the pause threshold.
	ctx := context.Background()
	d, err := m.Add(ctx, rawurl)
	if err != nil {
		fail("add: %v", err)
	}
	if err := m.Start(d.ID); err != nil {
		fail("start: %v", err)
	}
	deadline := time.Now().Add(180 * time.Second)
	for time.Now().Before(deadline) {
		if only(m).Done >= 31000000 {
			break
		}
		time.Sleep(time.Second)
	}
	in := only(m)
	if in.Done < 31000000 {
		fail("progress stall: done=%d status=%v err=%s", in.Done, in.Status, in.Err)
	}
	fmt.Printf("PROGRESS_OK done=%d\n", in.Done)

	// 3. Pause: wait for the paused state, then mid-flight bytes must freeze.
	m.Pause(d.ID)
	deadline = time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if only(m).Status == engine.StatusPaused {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if st := only(m).Status; st != engine.StatusPaused {
		fail("pause: status %v, want paused", st)
	}
	b1 := only(m).Done
	time.Sleep(6 * time.Second)
	b2 := only(m).Done
	if b1 != b2 || b1 == 0 {
		fail("pause did not freeze: b1=%d b2=%d", b1, b2)
	}
	fmt.Printf("PAUSE_OK frozen=%d\n", b1)

	// 4. In-process resume: progress must grow again.
	if err := m.Start(d.ID); err != nil {
		fail("resume: %v", err)
	}
	time.Sleep(8 * time.Second)
	b3 := only(m).Done
	if b3 <= b2 {
		fail("resume did not advance: b2=%d b3=%d", b2, b3)
	}
	fmt.Printf("RESUME_OK grew %d -> %d\n", b2, b3)

	// 5. Graceful close mid-flight, then a fresh manager on the same
	// folders must reload the download and resume it from disk state.
	m.Close()
	m2, err := engine.NewManager(dir, dir)
	if err != nil {
		fail("manager2: %v", err)
	}
	re := only(m2)
	if re.Done < b2 {
		fail("reload lost progress: had %d, loaded %d", b2, re.Done)
	}
	fmt.Printf("RELOAD_OK done=%d status=%v\n", re.Done, re.Status)
	m2.ResumeInterrupted()
	if only(m2).Status != engine.StatusRunning {
		// A paused (not interrupted) row resumes via Start.
		if err := m2.Start(re.ID); err != nil {
			fail("restart-resume: %v", err)
		}
	}
	deadline = time.Now().Add(300 * time.Second)
	for time.Now().Before(deadline) {
		if only(m2).Status == engine.StatusDone {
			break
		}
		time.Sleep(time.Second)
	}
	fin := only(m2)
	if fin.Status != engine.StatusDone {
		fail("no completion after restart-resume: status=%v done=%d err=%s", fin.Status, fin.Done, fin.Err)
	}
	fmt.Printf("DONE_OK done=%d\n", fin.Done)
	m2.Close()

	// 6. Byte integrity: sha256 of the delivered file.
	f, err := os.Open(filepath.Join(dir, "file.bin"))
	if err != nil {
		fail("open final: %v", err)
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		f.Close()
		fail("hash read: %v", err)
	}
	f.Close()
	got := strings.ToUpper(fmt.Sprintf("%x", h.Sum(nil)))
	if got != refHash {
		fail("hash %s, want %s", got, refHash)
	}
	fmt.Printf("HASH_OK %s\n", got)
	fmt.Println("ALL_PASS")
}
