package toolfetch

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

// fakeAsset builds a small deterministic "release asset": a zip holding an
// exe-shaped entry, served by the test's own logic below.
func fakeZip(t *testing.T, entry, content string) (path string, sum string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "asset.zip")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, err := zw.Create("pkg-1.0" + entry)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(b)
	return p, hex.EncodeToString(h[:])
}

func TestEnsureZipExtractAndCache(t *testing.T) {
	asset, sum := fakeZip(t, "/bin/tool.exe", "MZ fake exe bytes")
	data, err := os.ReadFile(asset)
	if err != nil {
		t.Fatal(err)
	}
	// Serve the asset from a local static handler via a file read: Ensure
	// only takes URLs, so point it at an httptest server.
	tool := Tool{Name: "tool", Version: "1.0", ExeName: "tool.exe", ZipEntry: "/bin/tool.exe", SHA256: sum}
	cfg := t.TempDir()

	srv := staticServer(t, data)
	defer srv.Close()
	tool.URL = srv.URL

	var calls int
	p, err := Ensure(context.Background(), cfg, tool, func(done, total int64) { calls++ })
	if err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	if calls == 0 {
		t.Fatal("progress never reported")
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "MZ fake exe bytes" {
		t.Fatalf("extracted %q", b)
	}
	// Second call must use the cache (server gone, still succeeds).
	srv.Close()
	p2, err := Ensure(context.Background(), cfg, tool, nil)
	if err != nil || p2 != p {
		t.Fatalf("cached Ensure: %v %q", err, p2)
	}
}

func TestEnsureRejectsBadHash(t *testing.T) {
	data := []byte("tampered bytes")
	tool := Tool{Name: "tool", Version: "1.0", ExeName: "tool.exe",
		SHA256: "0000000000000000000000000000000000000000000000000000000000000000"}
	cfg := t.TempDir()
	srv := staticServer(t, data)
	defer srv.Close()
	tool.URL = srv.URL
	if _, err := Ensure(context.Background(), cfg, tool, nil); err != ErrHashMismatch {
		t.Fatalf("want ErrHashMismatch, got %v", err)
	}
	if _, err := os.Stat(Path(cfg, tool)); !os.IsNotExist(err) {
		t.Fatal("unverified bytes were kept")
	}
	if n, _ := os.ReadDir(Dir(cfg)); len(n) != 0 {
		t.Fatalf("cache dir not clean: %v", n)
	}
}

func TestEnsureUnsupported(t *testing.T) {
	_, err := Ensure(context.Background(), t.TempDir(), Tool{Name: "x", ExeName: "x"}, nil)
	if err != ErrUnsupportedPlatform {
		t.Fatalf("want ErrUnsupportedPlatform, got %v", err)
	}
}
