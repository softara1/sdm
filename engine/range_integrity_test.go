package engine

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestRangePartialResponseRetriesRemainingBytes(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Header.Get("Range") == "bytes=0-7" {
			w.Header().Set("Content-Range", "bytes 0-3/8")
			w.WriteHeader(206)
			fmt.Fprint(w, "0123")
			return
		}
		if r.Header.Get("Range") != "bytes=4-7" {
			t.Errorf("unexpected retry range %s", r.Header.Get("Range"))
			http.Error(w, "range", 416)
			return
		}
		w.Header().Set("Content-Range", "bytes 4-7/8")
		w.WriteHeader(206)
		fmt.Fprint(w, "4567")
	}))
	defer srv.Close()
	dir := t.TempDir()
	f, e := os.Create(filepath.Join(dir, "part"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	d := &Download{ID: "partial", URL: srv.URL, Size: 8, Dir: dir, Filename: "partial.bin", limiter: &RateLimiter{}}
	seg := &Segment{Start: 0, End: 7}
	if e = d.runSegment(context.Background(), srv.Client(), f, seg); e != nil {
		t.Fatal(e)
	}
	if seg.Done != 8 || requests.Load() != 2 {
		t.Fatalf("short range silently treated as complete: bytes=%d requests=%d", seg.Done, requests.Load())
	}
	got, e := os.ReadFile(f.Name())
	if e != nil || string(got) != "01234567" {
		t.Fatalf("wrong output %q: %v", got, e)
	}
}

func TestRangeImpossibleDeclaredEndRejectedBeforeWriting(t *testing.T) {
	for _, header := range []string{"bytes 0-9/8", "bytes 0-8/10", "bytes 0--1/8"} {
		t.Run(header, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Range", header)
				w.WriteHeader(206)
				fmt.Fprint(w, "01234567")
			}))
			defer srv.Close()
			dir := t.TempDir()
			f, e := os.Create(filepath.Join(dir, "part"))
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			d := &Download{ID: "bad-end", URL: srv.URL, Size: 8, Dir: dir, Filename: "bad.bin", limiter: &RateLimiter{}}
			seg := &Segment{Start: 0, End: 7}
			if d.fetchRange(context.Background(), srv.Client(), f, seg) == nil {
				t.Fatal("invalid range accepted")
			}
			if seg.Done != 0 {
				t.Fatal("invalid response wrote bytes before rejection")
			}
		})
	}
}

func TestRangeServerCapsDoNotConsumeFailureBudget(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		var from, to int64
		if _, e := fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-%d", &from, &to); e != nil || from < 0 || from > 7 {
			http.Error(w, "bad range", 416)
			return
		}
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/8", from, from))
		w.WriteHeader(206)
		fmt.Fprintf(w, "%d", from)
	}))
	defer srv.Close()
	dir := t.TempDir()
	f, e := os.Create(filepath.Join(dir, "part"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	d := &Download{ID: "capped", URL: srv.URL, Size: 8, Dir: dir, Filename: "capped.bin", limiter: &RateLimiter{}}
	seg := &Segment{Start: 0, End: 7}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if e = d.runSegment(ctx, srv.Client(), f, seg); e != nil {
		t.Fatalf("valid capped responses consumed retry budget: %v", e)
	}
	if seg.Done != 8 || requests.Load() != 8 {
		t.Fatalf("cap completion: %d bytes, %d requests", seg.Done, requests.Load())
	}
	got, e := os.ReadFile(f.Name())
	if e != nil || string(got) != "01234567" {
		t.Fatalf("wrong capped output %q: %v", got, e)
	}
}
