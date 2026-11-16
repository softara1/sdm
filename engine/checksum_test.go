package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func checksumFixture(t *testing.T, data []byte) (*Manager, *Download, string) {
	t.Helper()
	m := newQueueTestManager(t)
	dir := t.TempDir()
	p := filepath.Join(dir, "ملف عربي.bin")
	if e := os.WriteFile(p, data, 0600); e != nil {
		t.Fatal(e)
	}
	d := &Download{ID: "check", Filename: filepath.Base(p), Dir: dir, Status: StatusDone, Size: int64(len(data))}
	m.mu.Lock()
	m.byID[d.ID] = d
	m.mu.Unlock()
	return m, d, p
}
func TestChecksumExactLocalBytesAndStrictExpected(t *testing.T) {
	for _, data := range [][]byte{nil, []byte("abc"), testData(768 * 1024)} {
		m, d, _ := checksumFixture(t, data)
		want := sha256.Sum256(data)
		var last int64
		got, e := m.HashCompleted(context.Background(), d.ID, func(n, total int64) {
			if n < last || n > total {
				t.Error("invalid progress")
			}
			last = n
		})
		if e != nil || got != hex.EncodeToString(want[:]) {
			t.Fatalf("checksum %q %v", got, e)
		}
		normalized, e := NormalizeSHA256(" \n" + strings.ToUpper(got) + "\t")
		if e != nil || normalized != got {
			t.Fatal("normalization", e)
		}
	}
	for _, s := range []string{"", strings.Repeat("a", 63), strings.Repeat("a", 65), strings.Repeat("g", 64), strings.Repeat("a", 32) + " " + strings.Repeat("b", 31), "SHA256:" + strings.Repeat("a", 64)} {
		if _, e := NormalizeSHA256(s); !errors.Is(e, ErrChecksumInvalid) {
			t.Fatalf("accepted %q", s)
		}
	}
}
func TestChecksumRejectsIncompleteMissingSizeMismatchAndCancelled(t *testing.T) {
	m, d, p := checksumFixture(t, []byte("abc"))
	for _, s := range []Status{StatusQueued, StatusRunning, StatusPaused, StatusError} {
		d.setStatus(s)
		if _, e := m.HashCompleted(context.Background(), d.ID, nil); !errors.Is(e, ErrChecksumIncomplete) {
			t.Fatalf("accepted %s %v", s, e)
		}
	}
	d.setStatus(StatusDone)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := m.HashCompleted(ctx, d.ID, nil); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	d.Size = 4
	if _, e := m.HashCompleted(context.Background(), d.ID, nil); !errors.Is(e, ErrChecksumChanged) {
		t.Fatal("wrong size accepted", e)
	}
	d.Size = 3
	os.Remove(p)
	if _, e := m.HashCompleted(context.Background(), d.ID, nil); e == nil {
		t.Fatal("missing accepted")
	}
}
func TestChecksumDetectsMutationAndCancellationDuringRead(t *testing.T) {
	for _, mutation := range []string{"rewrite", "replace", "cancel", "remove-entry"} {
		t.Run(mutation, func(t *testing.T) {
			m, d, p := checksumFixture(t, testData(768*1024))
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			once := false
			sum, e := m.HashCompleted(ctx, d.ID, func(n, total int64) {
				if once {
					return
				}
				once = true
				switch mutation {
				case "rewrite":
					f, err := os.OpenFile(p, os.O_WRONLY, 0)
					if err != nil {
						t.Fatal(err)
					}
					_, err = f.WriteAt([]byte("changed"), 0)
					f.Close()
					if err != nil {
						t.Fatal(err)
					}
					future := time.Now().Add(time.Second)
					os.Chtimes(p, future, future)
				case "replace":
					os.Rename(p, p+".old")
					os.WriteFile(p, testData(768*1024), 0600)
				case "cancel":
					cancel()
				case "remove-entry":
					m.mu.Lock()
					delete(m.byID, d.ID)
					m.mu.Unlock()
				}
			})
			if e == nil || sum != "" {
				t.Fatalf("returned untrustworthy checksum after %s", mutation)
			}
		})
	}
}
