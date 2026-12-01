package bridge

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func pairReq(t *testing.T, method, url, origin string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(method, url, strings.NewReader(""))
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	return resp.StatusCode, m
}

func TestPairNeedsAllowAndHandsTokenOnce(t *testing.T) {
	s := New(0, "secrettoken", nil)
	s.Port = 0
	asked := make(chan string, 1)
	s.OnPair = func(o string) { asked <- o }
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	base := "http://" + s.Addr() + "/api/pair"
	ext := "chrome-extension://abcdef"

	// a normal web page (http origin or none) is refused
	if c, _ := pairReq(t, "POST", base, "https://evil.example"); c != 403 {
		t.Fatalf("web origin got %d", c)
	}
	if c, _ := pairReq(t, "POST", base, ""); c != 403 {
		t.Fatalf("no origin got %d", c)
	}
	c, m := pairReq(t, "POST", base, ext)
	if c != 200 || m["status"] != "pending" {
		t.Fatalf("pair start: %d %v", c, m)
	}
	id := m["id"].(string)
	if <-asked != ext {
		t.Fatal("OnPair not called with origin")
	}
	if o, ok := s.PendingPair(); !ok || o != ext {
		t.Fatal("pending not visible")
	}
	// before Allow: no token
	_, m = pairReq(t, "GET", base+"?id="+id, ext)
	if m["status"] != "pending" || m["token"] != nil {
		t.Fatalf("leaked before allow: %v", m)
	}
	// wrong id gets nothing
	if c, _ := pairReq(t, "GET", base+"?id=wrong", ext); c != 404 {
		t.Fatalf("wrong id got %d", c)
	}
	s.ApprovePair()
	_, m = pairReq(t, "GET", base+"?id="+id, ext)
	if m["status"] != "approved" || m["token"] != "secrettoken" {
		t.Fatalf("after allow: %v", m)
	}
	// one time only
	if c, _ := pairReq(t, "GET", base+"?id="+id, ext); c != 404 {
		t.Fatalf("token handed out twice (%d)", c)
	}
}

func TestPairDeny(t *testing.T) {
	s := New(0, "tok", nil)
	s.Port = 0
	s.OnPair = func(string) {}
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	base := "http://" + s.Addr() + "/api/pair"
	_, m := pairReq(t, "POST", base, "moz-extension://x")
	id := m["id"].(string)
	s.DenyPair()
	_, m = pairReq(t, "GET", base+"?id="+id, "moz-extension://x")
	if m["status"] != "denied" || m["token"] != nil {
		t.Fatalf("deny: %v", m)
	}
}
