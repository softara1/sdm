package engine

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestQueuedDownloadsReserveNamesBeforeDiskFilesExist(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="same.zip"`)
		w.Header().Set("Content-Length", "3")
	}))
	defer srv.Close()
	root := t.TempDir()
	m, e := NewManager(filepath.Join(root, "cfg"), filepath.Join(root, "files"))
	if e != nil {
		t.Fatal(e)
	}
	defer m.Close()
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, e := m.AddWithOptions(context.Background(), srv.URL, "", "", false)
			errs <- e
		}()
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	seen := map[string]bool{}
	for _, in := range m.Snapshot() {
		if seen[in.Filename] {
			t.Fatalf("queued items reserve the same destination: %q", in.Filename)
		}
		seen[in.Filename] = true
	}
	if len(seen) != 8 {
		t.Fatal("missing queued items")
	}
}

func TestQueuedNameReservationsSurviveReopenAndIgnoreCase(t *testing.T) {
	root := t.TempDir()
	cfg, dir := filepath.Join(root, "cfg"), filepath.Join(root, "files")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Header().Set("Content-Length", "3") }))
	defer srv.Close()
	m, e := NewManager(cfg, dir)
	if e != nil {
		t.Fatal(e)
	}
	a, e := m.AddWithOptions(context.Background(), srv.URL+"/1", dir, "Same.zip", false)
	if e != nil {
		t.Fatal(e)
	}
	m.Close()
	m, e = NewManager(cfg, dir)
	if e != nil {
		t.Fatal(e)
	}
	defer m.Close()
	b, e := m.AddWithOptions(context.Background(), srv.URL+"/2", dir, "same.zip", false)
	if e != nil {
		t.Fatal(e)
	}
	if strings.EqualFold(a.Filename, b.Filename) {
		t.Fatal("case-insensitive collision after reload")
	}
	c, e := m.AddWithOptions(context.Background(), srv.URL+"/3", filepath.Join(root, "other"), "Same.zip", false)
	if e != nil {
		t.Fatal(e)
	}
	if c.Filename != "Same.zip" {
		t.Fatal("unrelated destination unnecessarily renamed")
	}
	m.Remove(b.ID, false)
	d, e := m.AddWithOptions(context.Background(), srv.URL+"/4", dir, "same.zip", false)
	if e != nil {
		t.Fatal(e)
	}
	if d.Filename != b.Filename {
		t.Fatal("removed row reservation not released")
	}
}

func TestQueuedSameServerNameDownloadsKeepIndependentBytes(t *testing.T) {
	first, second := []byte("first distinct content"), []byte("second distinct content")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="same.bin"`)
		data := first
		if r.URL.Path == "/second" {
			data = second
		}
		http.ServeContent(w, r, "same.bin", time.Unix(1700000000, 0), bytes.NewReader(data))
	}))
	defer srv.Close()
	root := t.TempDir()
	m, e := NewManager(filepath.Join(root, "cfg"), filepath.Join(root, "files"))
	if e != nil {
		t.Fatal(e)
	}
	defer m.Close()
	a, e := m.AddWithOptions(context.Background(), srv.URL+"/first", "", "", false)
	if e != nil {
		t.Fatal(e)
	}
	b, e := m.AddWithOptions(context.Background(), srv.URL+"/second", "", "", false)
	if e != nil {
		t.Fatal(e)
	}
	if e = m.Start(a.ID); e != nil {
		t.Fatal(e)
	}
	if e = m.Start(b.ID); e != nil {
		t.Fatal(e)
	}
	waitStatus(t, m, a.ID, StatusDone, 3*time.Second)
	waitStatus(t, m, b.ID, StatusDone, 3*time.Second)
	for _, x := range []struct {
		d    *Download
		want []byte
	}{{a, first}, {b, second}} {
		got, e := os.ReadFile(filepath.Join(x.d.Dir, x.d.Filename))
		if e != nil || !bytes.Equal(got, x.want) {
			t.Fatal("distinct queued downloads collided", e)
		}
	}
}

func TestQueuedNameCannotAliasAnotherPartOrStateFile(t *testing.T) {
	root := t.TempDir()
	m, e := NewManager(filepath.Join(root, "cfg"), filepath.Join(root, "files"))
	if e != nil {
		t.Fatal(e)
	}
	defer m.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Header().Set("Content-Length", "3") }))
	defer srv.Close()
	var all []string
	for _, name := range []string{"a.bin", "a.bin.mnz.part", "a.bin.mnz.part.json", "B.bin.mnz.part", "B.bin"} {
		d, e := m.AddWithOptions(context.Background(), srv.URL, "", name, false)
		if e != nil {
			t.Fatal(e)
		}
		for _, path := range []string{d.Filename, d.Filename + ".mnz.part", d.Filename + ".mnz.part.json"} {
			for _, other := range all {
				if strings.EqualFold(path, other) {
					t.Fatal("final/part/state reservation collision")
				}
			}
			all = append(all, path)
		}
	}
}
