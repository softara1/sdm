// Package bridge exposes Munazzil to its browser extension through a small
// local HTTP API. It binds to the loopback interface only, requires a
// per-install bearer token on every request, and never talks to the network.
//
// © Sudan Net Team (فريق سودان نت). Independent code, no ads, no tracking.
package bridge

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultPort is the loopback port the bridge listens on when enabled.
const DefaultPort = 17654

// maxBody caps request bodies; an add request is a URL plus a file name.
const maxBody = 8 << 10

// AddFunc registers a download with the engine. destDir and filename may be
// empty; autostart=false leaves the item queued for the user to review.
type AddFunc func(ctx context.Context, rawurl, destDir, filename string, autostart bool) error

// ProbeResult is what the app learned about a URL without saving anything.
type ProbeResult struct {
	Size        int64
	ContentType string
}

// ProbeFunc asks the engine to look at a URL the way a download would
// (no cookies, no login) and report the size and content type, or an error
// when the server refuses. Nothing is queued or written.
type ProbeFunc func(ctx context.Context, rawurl string) (ProbeResult, error)

// Server is the local API server. Construct with New, then Start.
type Server struct {
	Port  int
	Token string
	Add   AddFunc
	Probe ProbeFunc

	mu   sync.Mutex
	http *http.Server
	ln   net.Listener
}

// NewToken returns a random 32-hex-char bearer token for first enable.
func NewToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// New builds a server. port<=0 selects DefaultPort.
func New(port int, token string, add AddFunc) *Server {
	if port <= 0 {
		port = DefaultPort
	}
	return &Server{Port: port, Token: token, Add: add}
}

// Running reports whether the listener is up.
func (s *Server) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ln != nil
}

// Addr is the bound address, useful in tests that ask for port 0.
func (s *Server) Addr() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ln == nil {
		return ""
	}
	return s.ln.Addr().String()
}

// Start binds 127.0.0.1 and serves in the background. Calling Start on a
// running server is a no-op.
func (s *Server) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ln != nil {
		return nil
	}
	if s.Token == "" {
		return errors.New("bridge: empty token")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(s.Port))
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/ping", s.withAuth(s.handlePing))
	mux.HandleFunc("/api/add", s.withAuth(s.handleAdd))
	mux.HandleFunc("/api/probe", s.withAuth(s.handleProbe))
	s.http = &http.Server{
		Handler:           extensionCORS(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	s.ln = ln
	h := s.http
	go func() { _ = h.Serve(ln) }()
	return nil
}

// Stop shuts the server down. Safe to call more than once.
func (s *Server) Stop() {
	s.mu.Lock()
	h, ln := s.http, s.ln
	s.http, s.ln = nil, nil
	s.mu.Unlock()
	if h != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = h.Shutdown(ctx)
	}
	if ln != nil {
		_ = ln.Close()
	}
}

func (s *Server) withAuth(next http.HandlerFunc) http.HandlerFunc {
	want := "Bearer " + s.Token
	return func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("Authorization")
		if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
			return
		}
		next(w, r)
	}
}

func (s *Server) handlePing(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "method_not_allowed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"app": "munazzil", "ok": true})
}

type probeRequest struct {
	URL string `json:"url"`
}

// handleProbe lets the browser extension check, before it gives up its own
// download, that the app can really fetch the same bytes.
func (s *Server) handleProbe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "method_not_allowed")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	var req probeRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_json")
		return
	}
	norm, err := normalizeURL(strings.TrimSpace(req.URL))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if s.Probe == nil {
		writeErr(w, http.StatusServiceUnavailable, "engine_unavailable")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	res, err := s.Probe(ctx, norm)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "probe_failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "size": res.Size, "content_type": res.ContentType})
}

type addRequest struct {
	URL      string `json:"url"`
	Filename string `json:"filename"`
	Referrer string `json:"referrer"`
	// Start asks the app to begin downloading now. Default false: the item
	// stays queued for the user to review.
	Start bool `json:"start"`
}

func (s *Server) handleAdd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "method_not_allowed")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	var req addRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_json")
		return
	}
	req.URL = strings.TrimSpace(req.URL)
	norm, err := normalizeURL(req.URL)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	req.URL = norm
	if len(req.Filename) > 240 || strings.ContainsAny(req.Filename, "\x00/\\") {
		writeErr(w, http.StatusBadRequest, "bad_filename")
		return
	}
	if s.Add == nil {
		writeErr(w, http.StatusServiceUnavailable, "engine_unavailable")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	if err := s.Add(ctx, req.URL, "", strings.TrimSpace(req.Filename), req.Start); err != nil {
		writeErr(w, http.StatusBadGateway, "add_failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "queued": true, "started": req.Start})
}

// normalizeURL accepts absolute http/https URLs, adding https:// when the
// scheme is omitted, and rejects anything else.
func normalizeURL(raw string) (string, error) {
	if raw == "" {
		return "", errors.New("empty_url")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", errors.New("bad_url")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errors.New("bad_scheme")
	}
	if u.User != nil {
		return "", errors.New("bad_url")
	}
	return u.String(), nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{"error": msg})
}

// extensionCORS lets browser extensions (and only them) call the local API
// when the browser does not grant host permissions up front (Firefox).
// A normal web page has an http(s) Origin and gets no CORS headers, so it
// cannot read answers or pass the preflight. The bearer token is still
// required for every real request.
func extensionCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		o := r.Header.Get("Origin")
		if strings.HasPrefix(o, "moz-extension://") || strings.HasPrefix(o, "chrome-extension://") {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", o)
			h.Set("Vary", "Origin")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
