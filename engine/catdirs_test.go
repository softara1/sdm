package engine

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCategoryDirsRouting(t *testing.T) {
	data := testData(2 << 20)
	srv := rangeServer(data, "archive.zip")
	defer srv.Close()
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	// Pause leaves a runner flushing state in the background; Close waits
	// for it so t.TempDir cleanup never races a late queue.json write.
	defer m.Close()
	m.Segments = 2
	m.SetCategoryDirs(true)
	if !m.CategoryDirs() {
		t.Fatal("CategoryDirs should be on")
	}
	d, err := m.Add(context.Background(), srv.URL+"/archive.zip")
	if err != nil {
		t.Fatal(err)
	}
	wantDir := filepath.Join(m.DownloadDir(), CatArchives.FolderName())
	if d.Dir != wantDir {
		t.Fatalf("dir = %q want %q", d.Dir, wantDir)
	}
	in := waitStatus(t, m, d.ID, StatusDone, 60*time.Second)
	got, err := os.ReadFile(filepath.Join(in.Dir, in.Filename))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(data) {
		t.Fatalf("size = %d want %d", len(got), len(data))
	}
	// A second download of the same name lands as a unique sibling inside
	// the same category folder.
	d2, err := m.Add(context.Background(), srv.URL+"/archive.zip")
	if err != nil {
		t.Fatal(err)
	}
	if d2.Filename == d.Filename {
		t.Fatal("second add should get a unique name")
	}
	if d2.Dir != wantDir {
		t.Fatalf("second dir = %q want %q", d2.Dir, wantDir)
	}
	m.Pause(d2.ID)
}

func TestCategoryDirsOffByDefaultAndPersists(t *testing.T) {
	dir := t.TempDir()
	m, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	if m.CategoryDirs() {
		t.Fatal("should default to off")
	}
	m.SetCategoryDirs(true)
	m2, err := NewManager(filepath.Join(dir, "cfg"), filepath.Join(dir, "dl"))
	if err != nil {
		t.Fatal(err)
	}
	if !m2.CategoryDirs() {
		t.Fatal("setting should persist across restart")
	}
}

func TestCategoryFolderNames(t *testing.T) {
	names := map[Category]string{
		CatArchives: "Compressed", CatDocuments: "Documents", CatMusic: "Music",
		CatPrograms: "Programs", CatVideo: "Video", CatOther: "",
	}
	for c, want := range names {
		if got := c.FolderName(); got != want {
			t.Errorf("%v = %q want %q", c, got, want)
		}
	}
}
