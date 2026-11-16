//go:build inputdiagnostic

package inputdiagnostic

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestSessionDoesNotReadOrChangeExistingApplicationData(t *testing.T) {
	existing := t.TempDir()
	t.Setenv("APPDATA", existing)
	t.Setenv("LOCALAPPDATA", existing)
	t.Setenv("XDG_CONFIG_HOME", existing)
	t.Setenv("HOME", existing)
	t.Setenv("USERPROFILE", existing)
	cfg := filepath.Join(existing, "Munazzil")
	if e := os.MkdirAll(cfg, 0700); e != nil {
		t.Fatal(e)
	}
	sentinels := map[string][]byte{
		"queue.json":    []byte(`[{"id":"existing-secret","url":"https://must-not-request.invalid/secret","status":"running","filename":"existing.bin"}]`),
		"queues.json":   []byte(`[{"id":"main","name":"existing","ids":["existing-secret"],"running":true,"max_concurrent":7,"max_retries":8}]`),
		"settings.json": []byte(`{"language":"en","sentinel":"do-not-change"}`),
	}
	for n, b := range sentinels {
		if e := os.WriteFile(filepath.Join(cfg, n), b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	s, e := Open()
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if filepath.Dir(s.Root) == existing || s.Root == cfg {
		t.Fatal("diagnostic uses app config root")
	}
	if len(s.Manager.Snapshot()) != 0 {
		t.Fatal("existing downloads were imported")
	}
	if e = s.Manager.ConfigureQueue("main", 3, 2); e != nil {
		t.Fatal(e)
	}
	qs := s.Manager.Queues()
	if len(qs) != 1 || qs[0].MaxConcurrent != 3 || qs[0].MaxRetries != 2 || qs[0].Running {
		t.Fatalf("unexpected isolated state: %+v", qs)
	}
	if _, e = os.Stat(filepath.Join(s.Root, "config", "queues.json")); e != nil {
		t.Fatal("isolated write missing", e)
	}
	for n, want := range sentinels {
		got, e := os.ReadFile(filepath.Join(cfg, n))
		if e != nil || !bytes.Equal(got, want) {
			t.Fatalf("existing %s changed: %v", n, e)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(s.Root); !os.IsNotExist(e) {
		t.Fatal("normal close left diagnostic state", e)
	}
	for n, want := range sentinels {
		got, e := os.ReadFile(filepath.Join(cfg, n))
		if e != nil || !bytes.Equal(got, want) {
			t.Fatalf("cleanup touched existing %s: %v", n, e)
		}
	}
}
func TestSessionsHaveDifferentTemporaryRoots(t *testing.T) {
	a, e := Open()
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	b, e := Open()
	if e != nil {
		t.Fatal(e)
	}
	defer b.Close()
	if a.Root == b.Root {
		t.Fatal("sessions share data")
	}
}
