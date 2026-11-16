package ui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"munazzil/engine"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestChecksumUIOnlySelectedCompletedAndAsyncLocalResult(t *testing.T) {
	u, m, _ := queueUI(t)
	u.openChecksum()
	if u.checksum.id != "" || u.checksum.err == "" {
		t.Fatal("no selection accepted")
	}
	u.lastSnap = []engine.Info{{ID: "paused", Status: engine.StatusPaused}}
	u.selectedID = "paused"
	u.openChecksum()
	if u.checksum.id != "" {
		t.Fatal("paused accepted")
	}
	data := []byte("Munazzil local checksum fixture")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(data) }))
	defer srv.Close()
	d, e := m.Add(context.Background(), srv.URL+"/fixture.bin")
	if e != nil {
		t.Fatal(e)
	}
	until := time.Now().Add(2 * time.Second)
	for time.Now().Before(until) {
		u.lastSnap = m.Snapshot()
		if len(u.lastSnap) > 0 && u.lastSnap[0].Status == engine.StatusDone {
			break
		}
		time.Sleep(time.Millisecond)
	}
	u.selectedID = d.ID
	u.openChecksum()
	if u.checksum.id != d.ID {
		t.Fatal("completed not selected")
	}
	u.startChecksum()
	if !u.checksum.busy {
		t.Fatal("not async")
	}
	select {
	case result := <-u.checksum.result:
		want := sha256.Sum256(data)
		if result.err != nil || result.sum != hex.EncodeToString(want[:]) {
			t.Fatalf("bad async result %+v", result)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("checksum stalled")
	}
	u.closeChecksum()
	if u.checksum.open {
		t.Fatal("close failed")
	}
}
