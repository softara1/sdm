package engine

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestProbeRejectsWebPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/landing":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte("<html>sign in</html>"))
		default:
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Length", "5")
			_, _ = w.Write([]byte("hello"))
		}
	}))
	defer srv.Close()
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, _, _, err := m.probe(context.Background(), srv.URL+"/landing"); !errors.Is(err, ErrWebPage) {
		t.Fatalf("web page link: err=%v, want ErrWebPage", err)
	}
	if _, _, _, _, _, err := m.probe(context.Background(), srv.URL+"/file.zip"); err != nil {
		t.Fatalf("real file rejected: %v", err)
	}
}
