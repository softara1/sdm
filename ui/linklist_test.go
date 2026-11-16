package ui

import (
	"bytes"
	"context"
	"io"
	"munazzil/engine"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestLinkListPreviewDoesNotContactAndImportedBatchNeverStarts(t *testing.T) {
	u, m, _ := queueUI(t)
	var heads, gets atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "3")
		if r.Method == http.MethodHead {
			heads.Add(1)
			return
		}
		gets.Add(1)
		io.WriteString(w, "abc")
	}))
	defer srv.Close()
	u.queueMode.Value = false
	u.openLinkList(false)
	u.links.editor.SetText(srv.URL + "/file.txt\n" + srv.URL + "/file.txt")
	if !u.reviewLinkList() || !u.batchOpen || u.links.open || !u.batchImported {
		t.Fatal("preview did not route to review")
	}
	if heads.Load() != 0 || gets.Load() != 0 || len(m.Snapshot()) != 0 {
		t.Fatal("preview contacted host or registered downloads")
	}
	u.startBatchAdd()
	// Changing the ordinary add setting after submission must not affect the
	// imported list's captured queued-only policy or race with the goroutine.
	u.queueMode.Value = true
	until := time.Now().Add(2 * time.Second)
	complete := false
	for time.Now().Before(until) {
		u.addMu.Lock()
		adding := u.adding
		u.addMu.Unlock()
		if !adding {
			complete = true
			break
		}
		time.Sleep(time.Millisecond)
	}
	if !complete {
		t.Fatal("add stalled")
	}
	snap := m.Snapshot()
	if len(snap) != 1 || snap[0].Status != engine.StatusQueued || heads.Load() != 1 || gets.Load() != 0 {
		t.Fatalf("import start policy: rows=%d heads=%d gets=%d", len(snap), heads.Load(), gets.Load())
	}
}
func TestLinkListRejectedPreviewKeepsQueueUnchanged(t *testing.T) {
	u, m, _ := queueUI(t)
	u.openLinkList(false)
	u.links.editor.SetText("https://example.test/a\nfile:///secret")
	if u.reviewLinkList() || u.batchOpen || !u.links.open || !u.links.bad || len(m.Snapshot()) != 0 {
		t.Fatal("invalid import partially applied")
	}
}
func TestLinkListTextFileRoundTripAndBounds(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "قائمة.txt")
	if e := saveLinkListFile(path, "# exported\nhttps://example.test/ملف.zip\n"); e != nil {
		t.Fatal(e)
	}
	got, e := readLinkListFile(path)
	if e != nil || got != "https://example.test/ملف.zip" {
		t.Fatal("file round trip", e)
	}
	if e := saveLinkListFile(path, "http://example.test/replaced\n"); e != nil {
		t.Fatal(e)
	}
	got, e = readLinkListFile(path)
	if e != nil || got != "http://example.test/replaced" {
		t.Fatal("replacement", e)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatal("temporary file leaked")
	}
	if e := os.WriteFile(path, bytes.Repeat([]byte{'#'}, engine.MaxLinkListBytes+1), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := readLinkListFile(path); e == nil {
		t.Fatal("oversize file accepted")
	}
	if _, e := readLinkListFile(dir); e == nil {
		t.Fatal("directory accepted")
	}
	if e := saveLinkListFile(dir, "new"); e == nil {
		t.Fatal("directory overwritten")
	}
	entries, _ = os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatal("failed save leaked temp file")
	}
}
func TestLinkListExportIsSnapshotOnly(t *testing.T) {
	u, m, _ := queueUI(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Header().Set("Content-Length", "3") }))
	defer srv.Close()
	if _, e := m.AddWithOptions(context.Background(), srv.URL+"/a?token=secret", "", "", false); e != nil {
		t.Fatal(e)
	}
	u.openLinkList(true)
	if u.links.editor.Text() != "" || !strings.Contains(u.links.summary, "1") {
		t.Fatal("sensitive query exported")
	}
}
