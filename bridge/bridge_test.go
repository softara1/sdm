package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// startTestServer binds on an ephemeral loopback port and returns the server
// plus its base URL.
func startTestServer(t *testing.T, add AddFunc) (*Server, string) {
	t.Helper()
	tok, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	s := New(0, tok, add)
	// Port 0 semantics: New maps <=0 to DefaultPort, so bind explicitly via a
	// server with DefaultPort would collide across tests; use a free port.
	lnPort := freePort(t)
	s.Port = lnPort
	if err := s.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(s.Stop)
	return s, fmt.Sprintf("http://127.0.0.1:%d", lnPort)
}

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func TestNewTokenUnique(t *testing.T) {
	a, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != 32 || len(b) != 32 {
		t.Fatalf("token length: %d %d", len(a), len(b))
	}
	if a == b {
		t.Fatal("tokens collide")
	}
}

func TestPingRequiresAuth(t *testing.T) {
	_, base := startTestServer(t, nil)
	// no header
	resp, err := http.Get(base + "/api/ping")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("no-auth status = %d, want 401", resp.StatusCode)
	}
	// wrong token
	req, _ := http.NewRequest(http.MethodGet, base+"/api/ping", nil)
	req.Header.Set("Authorization", "Bearer deadbeef")
	resp2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong-token status = %d, want 401", resp2.StatusCode)
	}
}

func TestPingOK(t *testing.T) {
	s, base := startTestServer(t, nil)
	req, _ := http.NewRequest(http.MethodGet, base+"/api/ping", nil)
	req.Header.Set("Authorization", "Bearer "+s.Token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["app"] != "munazzil" || body["ok"] != true {
		t.Fatalf("body = %v", body)
	}
}

func TestAddQueuesDownload(t *testing.T) {
	var mu sync.Mutex
	var gotURL, gotName string
	var gotAuto bool
	add := func(ctx context.Context, rawurl, dir, name string, autostart bool) error {
		mu.Lock()
		gotURL, gotName, gotAuto = rawurl, name, autostart
		mu.Unlock()
		if dir != "" {
			t.Errorf("bridge must not pick a dir, got %q", dir)
		}
		return nil
	}
	s, base := startTestServer(t, add)
	payload := `{"url":"https://example.test/file.zip","filename":"file.zip","referrer":"https://example.test/"}`
	req, _ := http.NewRequest(http.MethodPost, base+"/api/add", strings.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+s.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("status = %d body %s", resp.StatusCode, b)
	}
	mu.Lock()
	defer mu.Unlock()
	if gotURL != "https://example.test/file.zip" {
		t.Fatalf("url = %q", gotURL)
	}
	if gotName != "file.zip" {
		t.Fatalf("name = %q", gotName)
	}
	if gotAuto {
		t.Fatal("bridge adds must stay queued (autostart=false)")
	}
}

func TestAddNormalizesScheme(t *testing.T) {
	var gotURL string
	add := func(ctx context.Context, rawurl, dir, name string, autostart bool) error {
		gotURL = rawurl
		return nil
	}
	s, base := startTestServer(t, add)
	payload := `{"url":"example.test/a.bin"}`
	req, _ := http.NewRequest(http.MethodPost, base+"/api/add", strings.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+s.Token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if gotURL != "https://example.test/a.bin" {
		t.Fatalf("normalized = %q", gotURL)
	}
}

func TestAddRejectsBadInput(t *testing.T) {
	s, base := startTestServer(t, func(ctx context.Context, rawurl, dir, name string, autostart bool) error {
		t.Error("add must not run for rejected input")
		return nil
	})
	cases := []struct{ name, body string }{
		{"not json", `not-json`},
		{"empty url", `{"url":""}`},
		{"ftp scheme", `{"url":"ftp://example.test/f"}`},
		{"no host", `{"url":"https://"}`},
		{"userinfo", `{"url":"https://u:p@example.test/f"}`},
		{"traversal name", `{"url":"https://example.test/f","filename":"../evil.exe"}`},
		{"unknown field", `{"url":"https://example.test/f","hack":1}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req, _ := http.NewRequest(http.MethodPost, base+"/api/add", strings.NewReader(tc.body))
			req.Header.Set("Authorization", "Bearer "+s.Token)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", resp.StatusCode)
			}
		})
	}
}

func TestAddMethodNotAllowed(t *testing.T) {
	s, base := startTestServer(t, nil)
	req, _ := http.NewRequest(http.MethodGet, base+"/api/add", nil)
	req.Header.Set("Authorization", "Bearer "+s.Token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", resp.StatusCode)
	}
}

func TestAddPropagatesEngineError(t *testing.T) {
	add := func(ctx context.Context, rawurl, dir, name string, autostart bool) error {
		return fmt.Errorf("disk full")
	}
	s, base := startTestServer(t, add)
	payload := `{"url":"https://example.test/f.zip"}`
	req, _ := http.NewRequest(http.MethodPost, base+"/api/add", strings.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+s.Token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", resp.StatusCode)
	}
}

func TestStopStartIdempotent(t *testing.T) {
	s, base := startTestServer(t, nil)
	if !s.Running() {
		t.Fatal("expected running")
	}
	if err := s.Start(); err != nil {
		t.Fatalf("second start: %v", err)
	}
	s.Stop()
	if s.Running() {
		t.Fatal("expected stopped")
	}
	s.Stop() // again: must not panic
	req, _ := http.NewRequest(http.MethodGet, base+"/api/ping", nil)
	req.Header.Set("Authorization", "Bearer "+s.Token)
	client := &http.Client{Timeout: 300 * time.Millisecond}
	if _, err := client.Do(req); err == nil {
		t.Fatal("request should fail after stop")
	}
}

func TestStartRejectsEmptyToken(t *testing.T) {
	s := New(0, "", nil)
	if err := s.Start(); err == nil {
		t.Fatal("expected error for empty token")
	}
}

func TestAddStartFlagStartsDownload(t *testing.T) {
	var mu sync.Mutex
	var gotAuto bool
	add := func(ctx context.Context, rawurl, dir, name string, autostart bool) error {
		mu.Lock()
		gotAuto = autostart
		mu.Unlock()
		return nil
	}
	s, base := startTestServer(t, add)
	payload := `{"url":"https://example.test/a.zip","start":true}`
	req, _ := http.NewRequest(http.MethodPost, base+"/api/add", strings.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+s.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	mu.Lock()
	defer mu.Unlock()
	if !gotAuto {
		t.Fatal("start:true must reach the engine as autostart=true")
	}
}

func TestProbeEndpoint(t *testing.T) {
	s, base := startTestServer(t, func(ctx context.Context, rawurl, dir, name string, autostart bool) error { return nil })
	s.Probe = func(ctx context.Context, rawurl string) (ProbeResult, error) {
		if strings.Contains(rawurl, "refused") {
			return ProbeResult{}, errors.New("403")
		}
		return ProbeResult{Size: 1234, ContentType: "application/zip"}, nil
	}
	post := func(body string, auth bool) (int, string) {
		req, _ := http.NewRequest(http.MethodPost, base+"/api/probe", strings.NewReader(body))
		if auth {
			req.Header.Set("Authorization", "Bearer "+s.Token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	if c, _ := post(`{"url":"http://example.test/a.zip"}`, false); c != 401 {
		t.Fatalf("probe without token must be 401, got %d", c)
	}
	c, b := post(`{"url":"http://example.test/a.zip"}`, true)
	if c != 200 || !strings.Contains(b, `"size":1234`) || !strings.Contains(b, "application/zip") {
		t.Fatalf("probe: %d %s", c, b)
	}
	if c, _ := post(`{"url":"http://example.test/refused"}`, true); c != 502 {
		t.Fatalf("refused probe must be 502, got %d", c)
	}
	if c, _ := post(`{"url":"file:///etc/passwd"}`, true); c != 400 {
		t.Fatalf("non-http probe must be 400, got %d", c)
	}
}

func TestExtensionCORSOnlyForExtensions(t *testing.T) {
	_, base := startTestServer(t, func(context.Context, string, string, string, bool) error { return nil })
	do := func(method, origin string) *http.Response {
		req, _ := http.NewRequest(method, base+"/api/ping", nil)
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp
	}
	r := do(http.MethodOptions, "moz-extension://abc")
	if r.StatusCode != http.StatusNoContent || r.Header.Get("Access-Control-Allow-Origin") != "moz-extension://abc" {
		t.Fatalf("extension preflight not allowed: %d %v", r.StatusCode, r.Header)
	}
	r = do(http.MethodOptions, "https://evil.example")
	if r.Header.Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("web page origin must get no CORS headers: %v", r.Header)
	}
	r = do(http.MethodGet, "http://127.0.0.1:1")
	if r.Header.Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("http origin must get no CORS headers")
	}
	r = do(http.MethodGet, "moz-extension://abc")
	if r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("real request without token must stay unauthorized, got %d", r.StatusCode)
	}
}

func TestAddMediaEndpoint(t *testing.T) {
	s, base := startTestServer(t, func(context.Context, string, string, string, bool) error { return nil })
	tok := s.Token
	var gotURL, gotQ, gotF, gotRef string
	s.AddMedia = func(_ context.Context, u, q, f, ref string) error {
		gotURL, gotQ, gotF, gotRef = u, q, f, ref
		return nil
	}
	post := func(body string, auth bool) (int, map[string]any) {
		req, err := http.NewRequest(http.MethodPost, base+"/api/add-media", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if auth {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var j map[string]any
		_ = json.NewDecoder(res.Body).Decode(&j)
		return res.StatusCode, j
	}
	if code, _ := post(`{"url":"https://www.youtube.com/watch?v=jNQXAC9IVRw","quality":"360"}`, false); code != http.StatusUnauthorized {
		t.Fatalf("no token: got %d", code)
	}
	if code, _ := post(`{"url":"https://www.youtube.com/watch?v=jNQXAC9IVRw","quality":"4k"}`, true); code != http.StatusBadRequest {
		t.Fatalf("bad quality: got %d", code)
	}
	if code, _ := post(`{"url":"not a url","quality":"360"}`, true); code != http.StatusBadRequest {
		t.Fatalf("bad url: got %d", code)
	}
	code, j := post(`{"url":"https://www.youtube.com/watch?v=jNQXAC9IVRw","quality":"360","referrer":"https://www.youtube.com/"}`, true)
	if code != http.StatusOK || j["ok"] != true {
		t.Fatalf("ok case: %d %v", code, j)
	}
	if gotURL != "https://www.youtube.com/watch?v=jNQXAC9IVRw" || gotQ != "360" || gotRef != "https://www.youtube.com/" {
		t.Fatalf("func got %q %q %q", gotURL, gotQ, gotRef)
	}
	// A panel pick sends a format id, which must reach the resolver.
	code, j = post(`{"url":"https://www.youtube.com/watch?v=jNQXAC9IVRw","format":"22"}`, true)
	if code != http.StatusOK || j["ok"] != true || gotF != "22" {
		t.Fatalf("format case: %d %v format=%q", code, j, gotF)
	}
}

func TestListMediaEndpoint(t *testing.T) {
	s, base := startTestServer(t, func(context.Context, string, string, string, bool) error { return nil })
	var gotURL string
	s.ListMedia = func(_ context.Context, u string) (ListMediaResult, error) {
		gotURL = u
		return ListMediaResult{Lang: "ar", Title: "Test Clip", Rows: []MediaRow{
			{ID: "22", Ext: "mp4", Height: 720, Tbr: 2015, Size: 19000000},
			{ID: "137", Ext: "mp4", Height: 1080, Tbr: 3047, Merge: true},
			{ID: "140", Ext: "m4a", Tbr: 128, Audio: true},
		}}, nil
	}
	post := func(body string, auth bool) (int, map[string]any) {
		req, err := http.NewRequest(http.MethodPost, base+"/api/list-media", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if auth {
			req.Header.Set("Authorization", "Bearer "+s.Token)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var j map[string]any
		_ = json.NewDecoder(res.Body).Decode(&j)
		return res.StatusCode, j
	}
	if code, _ := post(`{"url":"https://www.youtube.com/watch?v=jNQXAC9IVRw"}`, false); code != http.StatusUnauthorized {
		t.Fatalf("no token: got %d", code)
	}
	if code, _ := post(`{"url":"not a url"}`, true); code != http.StatusBadRequest {
		t.Fatalf("bad url: got %d", code)
	}
	code, j := post(`{"url":"https://www.youtube.com/watch?v=jNQXAC9IVRw"}`, true)
	if code != http.StatusOK || j["ok"] != true || j["lang"] != "ar" || j["title"] != "Test Clip" {
		t.Fatalf("ok case: %d %v", code, j)
	}
	rows, _ := j["rows"].([]any)
	if len(rows) != 3 {
		t.Fatalf("rows: %v", j["rows"])
	}
	r1, _ := rows[1].(map[string]any)
	if r1["id"] != "137" || r1["merge"] != true {
		t.Fatalf("merge row: %v", r1)
	}
	if gotURL != "https://www.youtube.com/watch?v=jNQXAC9IVRw" {
		t.Fatalf("func got %q", gotURL)
	}
	// Without a handler the endpoint reports media unavailable.
	s.ListMedia = nil
	if code, _ := post(`{"url":"https://www.youtube.com/watch?v=jNQXAC9IVRw"}`, true); code != http.StatusServiceUnavailable {
		t.Fatalf("no handler: got %d", code)
	}
}

func TestAddMediaErrorMapping(t *testing.T) {
	s, base := startTestServer(t, func(context.Context, string, string, string, bool) error { return nil })
	for in, want := range map[string]string{
		"tool_missing":             "tool_missing",
		"needs_merge":              "needs_merge",
		"tool_failed: some reason": "resolve_failed",
	} {
		s.AddMedia = func(context.Context, string, string, string, string) error { return errors.New(in) }
		req, _ := http.NewRequest(http.MethodPost, base+"/api/add-media", strings.NewReader(`{"url":"https://youtu.be/x","quality":"best"}`))
		req.Header.Set("Authorization", "Bearer "+s.Token)
		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var j map[string]any
		_ = json.NewDecoder(res.Body).Decode(&j)
		res.Body.Close()
		if res.StatusCode != http.StatusBadGateway || j["error"] != want {
			t.Fatalf("%q: got %d %v, want %q", in, res.StatusCode, j, want)
		}
	}
}
