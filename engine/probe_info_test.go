package engine

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestProbeInfoReportsSizeTypeAndRefusals(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/file":
			http.ServeContent(w, r, "a.zip", testModTime, bytesReaderOf(5000))
		case "/login":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte("<html>login</html>"))
		default:
			http.Error(w, "no", http.StatusForbidden)
		}
	}))
	defer srv.Close()
	m, err := NewManager(t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	size, ct, err := m.ProbeInfo(context.Background(), srv.URL+"/file")
	if err != nil || size != 5000 {
		t.Fatalf("file: %d %q %v", size, ct, err)
	}
	size, ct, err = m.ProbeInfo(context.Background(), srv.URL+"/login")
	if err != nil || ct != "text/html" || size != 18 {
		t.Fatalf("login: %d %q %v", size, ct, err)
	}
	if _, _, err = m.ProbeInfo(context.Background(), srv.URL+"/secret"); err == nil {
		t.Fatal("403 must be an error")
	}
	if _, _, err = m.ProbeInfo(context.Background(), "ftp://x/y"); err == nil {
		t.Fatal("non-http must be an error")
	}
}

var testModTime = time.Unix(1700000000, 0)

func bytesReaderOf(n int) io.ReadSeeker { return bytes.NewReader(make([]byte, n)) }
