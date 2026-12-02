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

// AddMediaFunc resolves a video page address (YouTube watch page and
// similar) through the bundled yt-dlp tool and queues the direct file.
// quality is one of the badge's choices (best, 720, 480, 360, audio),
// already validated by the handler. format is a yt-dlp format id picked
// from the panel's list; when set it wins over quality.
type AddMediaFunc func(ctx context.Context, pageURL, quality, format, referrer string) error

// MediaRow is one format row for the video-page panel.
type MediaRow struct {
	ID     string  `json:"id"`
	Ext    string  `json:"ext"`
	Height int     `json:"height"`
	Tbr    float64 `json:"tbr"`
	Size   int64   `json:"size"`
	Audio  bool    `json:"audio"`
	Merge  bool    `json:"merge"`
}

// ListMediaResult is /api/list-media's answer: the page title, the app's
// language for row labels, and the format rows.
type ListMediaResult struct {
	Lang  string
	Title string
	Rows  []MediaRow
}

// ListMediaFunc lists every format a video page offers (the panel's rows).
type ListMediaFunc func(ctx context.Context, pageURL string) (ListMediaResult, error)

// Server is the local API server. Construct with New, then Start.
type Server struct {
	Port      int
	Token     string
	Add       AddFunc
	AddMedia  AddMediaFunc
	ListMedia ListMediaFunc
	Probe     ProbeFunc
	// OnPair is called (from the HTTP goroutine) when a browser extension asks
	// to pair. The app shows a confirm dialog and then calls ApprovePair or
	// DenyPair. Nothing is handed out without that click.
	OnPair func(origin string)

	pairMu sync.Mutex
	pair   *pairEntry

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
	mux.HandleFunc("/api/add-media", s.withAuth(s.handleAddMedia))
	mux.HandleFunc("/api/list-media", s.withAuth(s.handleListMedia))
	mux.HandleFunc("/api/probe", s.withAuth(s.handleProbe))
	mux.HandleFunc("/api/pair", s.handlePair)
	s.http = &http.Server{
		Handler:           extensionCORS(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		// WriteTimeout must outlive the slowest handler: resolving a video
		// page through yt-dlp can take a minute on a slow line.
		WriteTimeout: 150 * time.Second,
		IdleTimeout:  30 * time.Second,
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

// mediaQualities are the quality keys the browser badge may send.
var mediaQualities = map[string]bool{
	"best": true, "720": true, "480": true, "360": true, "audio": true,
}

type addMediaRequest struct {
	URL      string `json:"url"`
	Quality  string `json:"quality"`
	Format   string `json:"format"`
	Referrer string `json:"referrer"`
}

// handleAddMedia queues a video page (YouTube and similar) after the app
// resolves it to a direct file with the bundled tool. Resolution is slow,
// so this handler gets a longer budget than /api/add.
func (s *Server) handleAddMedia(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "method_not_allowed")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	var req addMediaRequest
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
	if req.Format == "" && !mediaQualities[req.Quality] {
		writeErr(w, http.StatusBadRequest, "bad_quality")
		return
	}
	if len(req.Format) > 64 {
		writeErr(w, http.StatusBadRequest, "bad_format")
		return
	}
	if len(req.Referrer) > 2048 {
		writeErr(w, http.StatusBadRequest, "bad_referrer")
		return
	}
	if s.AddMedia == nil {
		writeErr(w, http.StatusServiceUnavailable, "media_unavailable")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()
	if err := s.AddMedia(ctx, norm, req.Quality, strings.TrimSpace(req.Format), strings.TrimSpace(req.Referrer)); err != nil {
		msg := "resolve_failed"
		switch {
		case strings.Contains(err.Error(), "tool_missing"):
			msg = "tool_missing"
		case strings.Contains(err.Error(), "needs_merge"):
			msg = "needs_merge"
		}
		writeErr(w, http.StatusBadGateway, msg)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "queued": true})
}

type listMediaRequest struct {
	URL string `json:"url"`
}

// handleListMedia answers the badge's "what formats does this page have"
// with the rows for its panel. Resolution is slow, so like /api/add-media
// this handler gets a longer budget.
func (s *Server) handleListMedia(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "method_not_allowed")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	var req listMediaRequest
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
	if s.ListMedia == nil {
		writeErr(w, http.StatusServiceUnavailable, "media_unavailable")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()
	res, err := s.ListMedia(ctx, norm)
	if err != nil {
		msg := "resolve_failed"
		if strings.Contains(err.Error(), "tool_missing") {
			msg = "tool_missing"
		}
		writeErr(w, http.StatusBadGateway, msg)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "lang": res.Lang, "title": res.Title, "rows": res.Rows,
	})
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

// pairEntry is one pairing request from a browser extension.
type pairEntry struct {
	id      string
	origin  string
	status  string // pending, approved, denied
	created time.Time
}

const (
	pairPendingTTL  = 2 * time.Minute
	pairApprovedTTL = 10 * time.Minute
)

func isExtensionOrigin(o string) bool {
	return strings.HasPrefix(o, "chrome-extension://") || strings.HasPrefix(o, "moz-extension://")
}

// handlePair lets a browser extension ask to pair without typing a token.
// Only requests that carry an extension Origin are served (a web page cannot
// forge that header), and the token is released only after the user clicks
// Allow inside the app. The token is handed out once.
func (s *Server) handlePair(w http.ResponseWriter, r *http.Request) {
	o := r.Header.Get("Origin")
	// Chrome does not send Origin on a plain cross-origin GET from an
	// extension, so only POST (which always carries it) must come from an
	// extension. GET is protected by the random one-time request id.
	if r.Method == http.MethodPost && !isExtensionOrigin(o) {
		writeErr(w, http.StatusForbidden, "extension_only")
		return
	}
	switch r.Method {
	case http.MethodPost:
		s.pairMu.Lock()
		p := s.pair
		if p == nil || p.status == "denied" || time.Since(p.created) > pairPendingTTL ||
			(p.status == "approved" && time.Since(p.created) > pairApprovedTTL) {
			b := make([]byte, 12)
			if _, err := rand.Read(b); err != nil {
				s.pairMu.Unlock()
				writeErr(w, http.StatusInternalServerError, "rand")
				return
			}
			p = &pairEntry{id: hex.EncodeToString(b), origin: o, status: "pending", created: time.Now()}
			s.pair = p
			cb := s.OnPair
			s.pairMu.Unlock()
			if cb != nil {
				cb(o)
			}
		} else {
			s.pairMu.Unlock()
		}
		writeJSON(w, http.StatusOK, map[string]any{"id": p.id, "status": p.status})
	case http.MethodGet:
		id := r.URL.Query().Get("id")
		s.pairMu.Lock()
		p := s.pair
		if p == nil || subtle.ConstantTimeCompare([]byte(id), []byte(p.id)) != 1 || time.Since(p.created) > pairApprovedTTL {
			s.pairMu.Unlock()
			writeErr(w, http.StatusNotFound, "no_such_request")
			return
		}
		if p.status == "pending" && time.Since(p.created) > pairPendingTTL {
			p.status = "denied"
		}
		st := p.status
		if st == "approved" {
			s.pair = nil // one-time hand-out
		}
		s.pairMu.Unlock()
		if st == "approved" {
			writeJSON(w, http.StatusOK, map[string]any{"status": st, "token": s.Token})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": st})
	default:
		writeErr(w, http.StatusMethodNotAllowed, "method_not_allowed")
	}
}

// PendingPair reports a pairing request waiting for the user's decision.
func (s *Server) PendingPair() (origin string, ok bool) {
	s.pairMu.Lock()
	defer s.pairMu.Unlock()
	if s.pair != nil && s.pair.status == "pending" && time.Since(s.pair.created) <= pairPendingTTL {
		return s.pair.origin, true
	}
	return "", false
}

// ApprovePair lets the waiting extension collect the token.
func (s *Server) ApprovePair() {
	s.pairMu.Lock()
	defer s.pairMu.Unlock()
	if s.pair != nil && s.pair.status == "pending" {
		s.pair.status = "approved"
		s.pair.created = time.Now()
	}
}

// DenyPair refuses the waiting extension.
func (s *Server) DenyPair() {
	s.pairMu.Lock()
	defer s.pairMu.Unlock()
	if s.pair != nil && s.pair.status == "pending" {
		s.pair.status = "denied"
	}
}
