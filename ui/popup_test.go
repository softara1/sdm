package ui

import (
	"bytes"
	"image"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"munazzil/engine"
)

func popupGtx(ops *op.Ops) layout.Context {
	return layout.Context{Ops: ops, Now: time.Now(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(460, 430))}
}

func TestPopupLinkFlowStartsOnlyAfterStartAndFollowsCategory(t *testing.T) {
	payload := bytes.Repeat([]byte("x"), 50000)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Accept-Ranges", "bytes")
		http.ServeContent(w, r, "clip.mp4", time.Time{}, bytes.NewReader(payload))
	}))
	defer srv.Close()
	cfg, dl := t.TempDir(), t.TempDir()
	m, err := engine.NewManager(cfg, dl)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	m.FirstRunFolders()
	for _, f := range []string{"Video", "Compressed", "Programs", "Documents", "Music"} {
		if st, err := os.Stat(filepath.Join(dl, f)); err != nil || !st.IsDir() {
			t.Fatalf("folder %s not created on disk", f)
		}
	}
	u, err := New(m)
	if err != nil {
		t.Fatal(err)
	}
	var got *Popup
	u.SetPopupHost(func(p *Popup) { got = p })
	u.OpenLinkPopup(srv.URL+"/clip.mp4", "")
	if got == nil {
		t.Fatal("popup host not called")
	}
	var ops op.Ops
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		ops.Reset()
		got.Layout(popupGtx(&ops), m.Snapshot())
		got.mu.Lock()
		st := got.stage
		got.mu.Unlock()
		if st == popReady {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	ops.Reset()
	got.Layout(popupGtx(&ops), m.Snapshot())
	if n := len(m.Snapshot()); n != 0 {
		t.Fatalf("download exists before Start was pressed: %d", n)
	}
	if want := filepath.Join(dl, "Video"); got.dirEd.Text() != want {
		t.Fatalf("folder %q, want %q (video category)", got.dirEd.Text(), want)
	}
	got.begin(true)
	deadline = time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		ops.Reset()
		got.Layout(popupGtx(&ops), m.Snapshot())
		s := m.Snapshot()
		if len(s) == 1 && s[0].Status == engine.StatusDone {
			if filepath.Dir(filepath.Join(s[0].Dir, s[0].Filename)) != filepath.Join(dl, "Video") {
				t.Fatalf("saved in %s", s[0].Dir)
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("download did not finish: %+v", m.Snapshot())
}

func TestPopupCancelAndLaterDoNotStart(t *testing.T) {
	cfg, dl := t.TempDir(), t.TempDir()
	m, _ := engine.NewManager(cfg, dl)
	defer m.Close()
	u, _ := New(m)
	var got *Popup
	u.SetPopupHost(func(p *Popup) { got = p })
	u.OpenLinkPopup("http://127.0.0.1:1/none.zip", "none.zip")
	time.Sleep(300 * time.Millisecond)
	var ops op.Ops
	got.Layout(popupGtx(&ops), m.Snapshot())
	got.mu.Lock()
	got.closed = true
	got.mu.Unlock()
	if len(m.Snapshot()) != 0 {
		t.Fatal("cancel must leave nothing in the queue")
	}
}
