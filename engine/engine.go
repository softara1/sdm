// Package engine implements Munazzil's HTTP download core:
// segmented parallel downloads with resume across restarts.
// Independent code, written for Munazzil (فريق سودان نت). No third-party
// download-manager code is copied or derived here.
package engine

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Status is the lifecycle state of a download.
type Status string

const (
	StatusQueued  Status = "queued"
	StatusRunning Status = "running"
	StatusPaused  Status = "paused"
	StatusDone    Status = "done"
	StatusError   Status = "error"
)

// Segment is one byte range of a file, [Start, End] inclusive.
type Segment struct {
	Start int64 `json:"start"`
	End   int64 `json:"end"`
	Done  int64 `json:"done"`
}

func (s *Segment) length() int64  { return s.End - s.Start + 1 }
func (s *Segment) complete() bool { return s.Done >= s.length() }

// Download is one file being fetched.
type Download struct {
	limiter *RateLimiter

	ID        string    `json:"id"`
	URL       string    `json:"url"`
	Filename  string    `json:"filename"`
	Dir       string    `json:"dir"`
	Size      int64     `json:"size"` // -1 when unknown
	ETag      string    `json:"etag"`
	LastMod   string    `json:"lastmod,omitempty"`
	Resumable bool      `json:"resumable"`
	Segments  []Segment `json:"segments,omitempty"`
	Status    Status    `json:"status"`
	Err       string    `json:"err,omitempty"`
	Created   time.Time `json:"created"`
	Desc      string    `json:"desc,omitempty"`     // free note typed in the file-info popup
	LastTry   time.Time `json:"last_try,omitempty"` // last start attempt

	// Pair downloads (video sites that serve picture and sound apart):
	// AudioURL is the sound track fetched after the video completes, then
	// FFmpeg merges both into the final file. AudioSize is learned during
	// the audio fetch; PairPhase tracks crash-safe progress ("",
	// pairVideo, pairAudio) across restarts.
	AudioURL  string `json:"audio_url,omitempty"`
	AudioSize int64  `json:"audio_size,omitempty"`
	PairPhase string `json:"pair_phase,omitempty"`

	cfgDir string // config dir for toolfetch; set by the Manager, not persisted

	done       int64 // atomic: bytes written so far (includes resumed progress)
	mu         sync.Mutex
	saveMu     sync.Mutex // serializes state-file writes (one shared tmp path)
	cancel     context.CancelFunc
	runErr     error
	lastSave   time.Time
	autoResume bool
	restarted  bool // already restarted once after the server swapped the resource
}

func (d *Download) partPath() string  { return filepath.Join(d.Dir, d.Filename+".mnz.part") }
func (d *Download) statePath() string { return d.partPath() + ".json" }
func (d *Download) videoPath() string { return filepath.Join(d.Dir, d.Filename+".mnz.video") }
func (d *Download) audioPath() string { return filepath.Join(d.Dir, d.Filename+".mnz.audio") }

// Pair phases, persisted so a crash mid-merge resumes where it stopped.
const (
	pairVideo = "video_done" // video file complete, audio not yet
	pairAudio = "audio_done" // both files present, merge not yet
)

func (d *Download) setStatus(s Status) {
	d.mu.Lock()
	d.Status = s
	d.mu.Unlock()
}

func (d *Download) setError(err error) {
	d.mu.Lock()
	d.Status = StatusError
	d.Err = err.Error()
	d.runErr = err
	d.mu.Unlock()
}

func (d *Download) firstErr() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.runErr
}

// Info is a point-in-time snapshot of a download for the UI.
type Info struct {
	ID        string
	URL       string
	Filename  string
	Dir       string
	Size      int64
	Done      int64
	Status    Status
	Err       string
	Resumable bool
	Segs      []Segment // copy of the byte ranges, for per-connection display
	Desc      string    // free note typed in the file-info popup
	LastTry   time.Time // last start attempt, zero when never tried
}

// errResourceChanged marks the server answering a ranged resume with a
// different resource (200 to an If-Range request, or a Content-Range
// that does not match what we asked for). Stitching that body into the
// part file would corrupt it, so the download restarts from scratch.
var errResourceChanged = errors.New("resource changed on server")

// A valid capped range made forward progress. Continue immediately without
// charging the failure/retry budget used for broken or interrupted responses.
var errPartialRange = errors.New("valid partial range completed")

// adoptResource records the replacement resource's validators and size
// so the fresh restart fetches the new content, not the old ghosts.
func (d *Download) adoptResource(h http.Header, size int64) {
	d.mu.Lock()
	if et := h.Get("ETag"); et != "" {
		d.ETag = et
	}
	if lm := h.Get("Last-Modified"); lm != "" {
		d.LastMod = lm
	}
	if size > 0 && size != d.Size {
		d.Size = size
		d.Segments = nil // force re-split on restart
	}
	d.mu.Unlock()
}

// Manager owns the download queue and persists it.
type Manager struct {
	mu       sync.Mutex
	cfgDir   string
	dlDir    string
	catDirs  bool // save new downloads into per-category subfolders
	list     []*Download
	byID     map[string]*Download
	client   *http.Client
	wg       sync.WaitGroup // running download goroutines; Close waits for them
	closed   bool           // set by Close; Start refuses to launch after it
	Segments int
	Limiter  *RateLimiter // shared cap across all segments and downloads

	queues []*Queue
}

// NewManager restores any previously saved queue; downloads that were
// running when the app last exited come back paused, ready to resume.
func NewManager(cfgDir, dlDir string) (*Manager, error) {
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dlDir, 0o755); err != nil {
		return nil, err
	}
	m := &Manager{
		cfgDir:  cfgDir,
		dlDir:   dlDir,
		catDirs: loadEngineSettings(cfgDir).CategoryDirs,
		byID:    map[string]*Download{},
		client: &http.Client{Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			ResponseHeaderTimeout: 30 * time.Second,
			IdleConnTimeout:       90 * time.Second,
			MaxIdleConnsPerHost:   32,
			// Some file hosts (files.catbox.moe observed) accept an
			// HTTP/2 connection yet never send response headers, so a
			// GET hangs until the header timeout. Bulk downloads gain
			// nothing from HTTP/2; stay on HTTP/1.1.
			TLSNextProto: map[string]func(string, *tls.Conn) http.RoundTripper{},
		}},
		Segments: 8,
		Limiter:  &RateLimiter{},
	}
	if err := m.load(); err != nil {
		return nil, err
	}
	m.loadQueues()
	return m, nil
}

// ResumeInterrupted restarts downloads that were running when the app
// last exited. Downloads the user paused stay paused.
func (m *Manager) ResumeInterrupted() {
	m.mu.Lock()
	var ids []string
	for _, d := range m.list {
		if d.autoResume {
			ids = append(ids, d.ID)
			d.autoResume = false
		}
	}
	m.mu.Unlock()
	for _, id := range ids {
		_ = m.Start(id)
	}
}

// DownloadDir returns the directory new downloads are saved to.
func (m *Manager) DownloadDir() string { return m.dlDir }

// CategoryDir is the on-disk folder a file of this name belongs in under
// the download directory (Video, Compressed, Programs, ... like IDM's).
func (m *Manager) CategoryDir(filename string) string {
	return filepath.Join(m.dlDir, Categorize(filename).FolderName())
}

// EnsureCategoryFolders creates the per-category folders on disk.
func (m *Manager) EnsureCategoryFolders() {
	for _, c := range []Category{CatArchives, CatDocuments, CatMusic, CatPrograms, CatVideo} {
		_ = os.MkdirAll(filepath.Join(m.dlDir, c.FolderName()), 0o755)
	}
}

// FirstRunFolders does what IDM does at install: on the very first start
// (no engine settings file yet) it turns per-category folders on and
// creates them. Later starts only re-create missing folders when the user
// kept the option on. Call from the app entry point, not from NewManager.
func (m *Manager) FirstRunFolders() {
	if _, err := os.Stat(engineSettingsFile(m.cfgDir)); err != nil {
		m.SetCategoryDirs(true)
	}
	if m.CategoryDirs() {
		m.EnsureCategoryFolders()
	}
}

// SetDescription stores the note typed in the file-info popup.
func (m *Manager) SetDescription(id, desc string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if d := m.byID[id]; d != nil {
		d.Desc = desc
		m.saveQueueLocked()
	}
}

// ConfigDir reports the app's config directory (queue and settings live
// there); the media resolver writes its error log alongside.
func (m *Manager) ConfigDir() string { return m.cfgDir }

// AddDirect queues a URL without probing it first. Used for media-page
// addresses that yt-dlp has just resolved: a second probe would double the
// requests against a signed, short-lived address and can be refused even
// though the real download will succeed. The size is discovered when the
// download starts; the file name comes from the video title. Always queued,
// never autostarted.
func (m *Manager) AddDirect(ctx context.Context, rawurl, destDir, wantName string) (*Download, error) {
	return m.AddDirectPair(ctx, rawurl, "", destDir, wantName)
}

// AddDirectPair is AddDirect for a video that arrives as separate video and
// audio files: the audio is fetched after the video and merged by FFmpeg.
func (m *Manager) AddDirectPair(ctx context.Context, rawurl, audioURL, destDir, wantName string) (*Download, error) {
	u, err := url.Parse(strings.TrimSpace(rawurl))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, errors.New("invalid URL: must start with http:// or https://")
	}
	filename := "video.mp4"
	if wantName != "" {
		filename = sanitizeFilename(wantName)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	dir := m.dlDir
	if m.catDirs {
		dir = filepath.Join(m.dlDir, Categorize(filename).FolderName())
	}
	if destDir != "" {
		dir = destDir
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	filename = m.uniqueNameIn(dir, filename)
	d := &Download{
		ID: newID(), URL: rawurl, Filename: filename, Dir: dir,
		Size: -1, Status: StatusQueued, Created: time.Now(),
		limiter: m.Limiter, cfgDir: m.cfgDir, AudioURL: audioURL,
	}
	m.list = append(m.list, d)
	m.byID[d.ID] = d
	m.saveQueueLocked()
	return d, nil
}

// Snapshot returns the current state of every download.
func (m *Manager) Snapshot() []Info {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Info, 0, len(m.list))
	for _, d := range m.list {
		d.mu.Lock()
		out = append(out, Info{
			ID: d.ID, URL: d.URL, Filename: d.Filename, Dir: d.Dir,
			Size: d.Size, Done: atomic.LoadInt64(&d.done),
			Status: d.Status, Err: d.Err, Resumable: d.Resumable,
			Segs: append([]Segment(nil), d.Segments...),
			Desc: d.Desc, LastTry: d.LastTry,
		})
		d.mu.Unlock()
	}
	return out
}

// Add probes the URL, queues the download and starts it immediately.
func (m *Manager) Add(ctx context.Context, rawurl string) (*Download, error) {
	return m.add(ctx, rawurl, true)
}

// ProbeResult carries what a URL probe could learn from the source.
// Size stays -1 when the server does not reveal a length.
type ProbeResult struct {
	Size      int64
	Filename  string
	Resumable bool
}

// ProbeURL probes a URL without registering a download: the file-info
// dialog shows the real name and size before the user picks a folder.
func (m *Manager) ProbeURL(ctx context.Context, rawurl string) (ProbeResult, error) {
	size, filename, _, _, resumable, err := m.probe(ctx, rawurl)
	return ProbeResult{Size: size, Filename: filename, Resumable: resumable}, err
}

// AddWithOptions registers a download with an explicit destination
// directory and file name chosen in the file-info dialog. destDir empty
// falls back to the default directory (plus category subfolder when
// enabled); filename empty keeps the probed name. autostart=false leaves
// it StatusQueued.
func (m *Manager) AddWithOptions(ctx context.Context, rawurl, destDir, filename string, autostart bool) (*Download, error) {
	return m.addFull(ctx, rawurl, destDir, filename, autostart)
}

// add registers a new download; autostart=false leaves it StatusQueued
// for a queue to pick up.
func (m *Manager) add(ctx context.Context, rawurl string, autostart bool) (*Download, error) {
	return m.addFull(ctx, rawurl, "", "", autostart)
}

func (m *Manager) addFull(ctx context.Context, rawurl, destDir, wantName string, autostart bool) (*Download, error) {
	u, err := url.Parse(strings.TrimSpace(rawurl))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, errors.New("invalid URL: must start with http:// or https://")
	}
	size, filename, etag, lastmod, resumable, err := m.probe(ctx, rawurl)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	dir := m.dlDir
	if m.catDirs {
		dir = filepath.Join(m.dlDir, Categorize(filename).FolderName())
	}
	if destDir != "" {
		dir = destDir
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	if wantName != "" {
		// The name typed in the file-info dialog is user input: give it
		// the same traversal/separator scrubbing as server names.
		filename = sanitizeFilename(wantName)
	}
	filename = m.uniqueNameIn(dir, filename)
	d := &Download{
		ID: newID(), URL: rawurl, Filename: filename, Dir: dir,
		Size: size, ETag: etag, LastMod: lastmod, Resumable: resumable,
		Status: StatusQueued, Created: time.Now(),
		limiter: m.Limiter, cfgDir: m.cfgDir,
	}
	m.list = append(m.list, d)
	m.byID[d.ID] = d
	m.saveQueueLocked()
	if autostart {
		go m.Start(d.ID)
	}
	return d, nil
}

// Start begins (or resumes) a download.
func (m *Manager) Start(id string) error {
	m.mu.Lock()
	d := m.byID[id]
	m.mu.Unlock()
	if d == nil {
		return errors.New("download not found")
	}
	d.mu.Lock()
	d.LastTry = time.Now()
	if d.Status == StatusRunning || d.Status == StatusDone {
		d.mu.Unlock()
		return nil
	}
	prev := d.Status
	d.Status = StatusRunning
	d.Err = ""
	d.runErr = nil
	d.restarted = false // a user-initiated retry earns one fresh restart
	ctx, cancel := context.WithCancel(context.Background())
	d.cancel = cancel
	d.mu.Unlock()
	m.mu.Lock()
	if m.closed {
		// Close already ran: never launch a runner behind its back,
		// it would write state files after Close returned.
		m.mu.Unlock()
		cancel()
		d.mu.Lock()
		d.Status = prev
		d.cancel = nil
		d.mu.Unlock()
		return errors.New("manager is closed")
	}
	m.saveQueueLocked()
	m.wg.Add(1)
	m.mu.Unlock()
	go func() {
		defer m.wg.Done()
		d.run(ctx, m.client, m.Segments)
		m.mu.Lock()
		m.saveQueueLocked()
		m.mu.Unlock()
	}()
	return nil
}

// Pause halts a running download; progress is kept on disk.
func (m *Manager) Pause(id string) { m.pauseDownload(id, true) }

// Internal queue stops preserve scheduled-resume ownership. An explicit
// Pause by the user revokes it, including while the file is already paused.
func (m *Manager) pauseDownload(id string, manual bool) {
	m.mu.Lock()
	d := m.byID[id]
	if manual {
		for _, q := range m.queues {
			kept := q.ResumeAtNext[:0]
			for _, v := range q.ResumeAtNext {
				if v != id {
					kept = append(kept, v)
				}
			}
			q.ResumeAtNext = kept
		}
		m.saveQueuesLocked()
	}
	m.mu.Unlock()
	if d == nil {
		return
	}
	d.mu.Lock()
	c := d.cancel
	d.mu.Unlock()
	if c != nil {
		c()
	}
}

// PauseAll halts every running download.
func (m *Manager) PauseAll() {
	for _, in := range m.Snapshot() {
		if in.Status == StatusRunning {
			m.Pause(in.ID)
		}
	}
}

// Close stops every queue, pauses everything and waits until every
// runner has flushed its state to disk, so quitting never races a
// state-file write.
func (m *Manager) Close() {
	m.mu.Lock()
	m.closed = true
	var qs []*Queue
	for _, q := range m.queues {
		if q.Running {
			qs = append(qs, q)
		}
	}
	m.mu.Unlock()
	for _, q := range qs {
		m.StopQueue(q.ID)
	}
	m.PauseAll()
	m.wg.Wait()
}

// StartAll resumes every paused or errored download.
func (m *Manager) StartAll() {
	for _, in := range m.Snapshot() {
		if in.Status == StatusPaused || in.Status == StatusError || in.Status == StatusQueued {
			_ = m.Start(in.ID)
		}
	}
}

// Remove deletes a download from the queue and, when delFiles is set,
// its partial files from disk.
func (m *Manager) Remove(id string, delFiles bool) {
	m.Pause(id)
	m.mu.Lock()
	defer m.mu.Unlock()
	d := m.byID[id]
	if d == nil {
		return
	}
	// give the runner a moment to stop and flush state
	if delFiles {
		go func() {
			time.Sleep(300 * time.Millisecond)
			_ = os.Remove(d.partPath())
			_ = os.Remove(d.videoPath())
			_ = os.Remove(d.audioPath())
			_ = os.Remove(filepath.Join(d.Dir, ".mnz-merge-"+d.Filename))
			_ = os.Remove(d.statePath())
		}()
	}
	delete(m.byID, id)
	for i, x := range m.list {
		if x == d {
			m.list = append(m.list[:i], m.list[i+1:]...)
			break
		}
	}
	m.saveQueueLocked()
}

// probe discovers size, filename and range support with a HEAD, falling
// back to a one-byte GET when HEAD is refused.
// RemoveCompleted drops finished rows from the queue. Files on disk are
// never touched; this only clears list entries.
func (m *Manager) RemoveCompleted() {
	for _, in := range m.Snapshot() {
		if in.Status == StatusDone {
			m.Remove(in.ID, false)
		}
	}
}

// ReDownload queues a fresh download of an existing row's URL. The new
// row gets a unique file name (uniqueName), so the earlier file stays
// exactly where it is.
func (m *Manager) ReDownload(ctx context.Context, id string) (*Download, error) {
	m.mu.Lock()
	d, ok := m.byID[id]
	var url string
	if ok {
		url = d.URL
	}
	m.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("download %s not found", id)
	}
	return m.Add(ctx, url)
}

// ErrWebPage means the link answered with a web page, not a file.
var ErrWebPage = errors.New("web_page: the link opens a web page, not a file")

// probe wraps probeRaw and refuses links that answer with an HTML page
// (a sign-in wall, an error page or a "click here" landing page), unless
// the user clearly asked for an .html file. It reuses the probe's own
// response: no extra request.
func (m *Manager) probe(ctx context.Context, rawurl string) (size int64, filename, etag, lastmod string, resumable bool, err error) {
	var ct string
	size, filename, etag, lastmod, resumable, err = m.probeRaw(ctx, rawurl, &ct)
	if err != nil {
		return
	}
	low := strings.ToLower(filename)
	if (ct == "text/html" || ct == "application/xhtml+xml") && !strings.HasSuffix(low, ".html") && !strings.HasSuffix(low, ".htm") {
		return size, filename, etag, lastmod, resumable, ErrWebPage
	}
	return
}

func (m *Manager) probeRaw(ctx context.Context, rawurl string, ctOut *string) (size int64, filename, etag, lastmod string, resumable bool, err error) {
	size = -1
	// A hung HEAD must not eat the whole probe budget: some servers
	// drip-feed even HEAD responses, delaying response headers past
	// the probe deadline. Give HEAD its own short context so the
	// one-byte ranged GET fallback keeps the remaining time.
	hctx, hcancel := context.WithTimeout(ctx, 8*time.Second)
	req, err := http.NewRequestWithContext(hctx, http.MethodHead, rawurl, nil)
	if err != nil {
		hcancel()
		return
	}
	resp, herr := m.client.Do(req)
	hcancel()
	if herr == nil {
		defer resp.Body.Close()
		if resp.StatusCode < 400 {
			*ctOut = strings.ToLower(strings.TrimSpace(strings.SplitN(resp.Header.Get("Content-Type"), ";", 2)[0]))
			size = resp.ContentLength
			etag = resp.Header.Get("ETag")
			lastmod = resp.Header.Get("Last-Modified")
			resumable = strings.Contains(strings.ToLower(resp.Header.Get("Accept-Ranges")), "bytes")
			filename = filenameFrom(resp.Header.Get("Content-Disposition"), rawurl)
			if size > 0 {
				return size, filename, etag, lastmod, resumable, nil
			}
			// A zero or missing Content-Length on HEAD cannot be
			// trusted: some hosts (files.catbox.moe observed) answer
			// HEAD with "Content-Length: 0" for real files. Verify
			// with a one-byte ranged GET before believing it.
			size = -1
		}
	}
	// fallback: 1-byte ranged GET
	req, err = http.NewRequestWithContext(ctx, http.MethodGet, rawurl, nil)
	if err != nil {
		return
	}
	req.Header.Set("Range", "bytes=0-0")
	resp2, gerr := m.client.Do(req)
	if gerr != nil {
		err = herr
		if err == nil {
			err = gerr
		}
		return
	}
	defer resp2.Body.Close()
	*ctOut = strings.ToLower(strings.TrimSpace(strings.SplitN(resp2.Header.Get("Content-Type"), ";", 2)[0]))
	if resp2.StatusCode == http.StatusPartialContent {
		resumable = true
		var a, b int64
		if _, serr := fmt.Sscanf(resp2.Header.Get("Content-Range"), "bytes %d-%d/%d", &a, &b, &size); serr != nil {
			size = -1
		}
	} else if resp2.StatusCode == http.StatusRequestedRangeNotSatisfiable {
		// A real empty file rejects even a one-byte range.
		size = 0
	} else if resp2.StatusCode < 400 {
		size = resp2.ContentLength
		if size < 0 {
			size = -1
		}
	} else {
		err = fmt.Errorf("server returned status %d", resp2.StatusCode)
		return
	}
	etag = resp2.Header.Get("ETag")
	lastmod = resp2.Header.Get("Last-Modified")
	filename = filenameFrom(resp2.Header.Get("Content-Disposition"), rawurl)
	return size, filename, etag, lastmod, resumable, nil
}

// filenameFrom picks a filename from Content-Disposition or the URL path.
func filenameFrom(cd, rawurl string) string {
	if cd != "" {
		if _, params, err := mime.ParseMediaType(cd); err == nil {
			if fn := params["filename"]; fn != "" {
				return sanitizeFilename(fn)
			}
		}
	}
	if u, err := url.Parse(rawurl); err == nil {
		base := filepath.Base(u.Path)
		if dec, err := url.PathUnescape(base); err == nil {
			base = dec
		}
		if base != "" && base != "/" && base != "." {
			return sanitizeFilename(base)
		}
	}
	return "download"
}

// sanitizeFilename makes a name safe on Windows and Unix.
func sanitizeFilename(name string) string {
	name = strings.Map(func(r rune) rune {
		switch {
		case r < 32:
			return -1
		case strings.ContainsRune(`<>:"/\|?*`, r):
			return '_'
		}
		return r
	}, name)
	name = strings.TrimRight(strings.TrimSpace(name), ". ")
	if name == "" {
		return "download"
	}
	runes := []rune(name)
	if len(runes) > 100 {
		name = string(runes[:100])
	}
	return name
}

// uniqueName avoids overwriting an existing final or partial file.
func (m *Manager) uniqueName(name string) string {
	return m.uniqueNameIn(m.dlDir, name)
}

// uniqueNameIn is uniqueName within a chosen destination directory.
func (m *Manager) uniqueNameIn(dir, name string) string {
	candidate := name
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 1; ; i++ {
		finalPath := filepath.Join(dir, candidate)
		partPath := finalPath + ".mnz.part"
		_, e1 := os.Stat(finalPath)
		_, e2 := os.Stat(partPath)
		if os.IsNotExist(e1) && os.IsNotExist(e2) && !m.reservedDestinationLocked(dir, candidate) {
			return candidate
		}
		candidate = fmt.Sprintf("%s (%d)%s", base, i, ext)
	}
}

// splitSegments divides size into n contiguous ranges.
func splitSegments(size int64, n int) []Segment {
	const minSeg = 1 << 20 // 1 MiB
	if n < 1 {
		n = 1
	}
	if size < minSeg {
		n = 1
	} else if max := int(size / minSeg); n > max {
		n = max
	}
	segs := make([]Segment, 0, n)
	per := size / int64(n)
	var start int64
	for i := 0; i < n; i++ {
		end := start + per - 1
		if i == n-1 {
			end = size - 1
		}
		segs = append(segs, Segment{Start: start, End: end})
		start = end + 1
	}
	return segs
}

// run executes the download to completion, pause or error.
func (d *Download) run(ctx context.Context, client *http.Client, segCount int) {
	// A pair download whose video half already finished (phase recorded)
	// continues with the sound track and merge instead of refetching the
	// video.
	d.mu.Lock()
	pairResume := d.AudioURL != "" && d.PairPhase != ""
	d.mu.Unlock()
	if pairResume {
		d.finish(ctx, client)
		return
	}
	var base int64
	for i := range d.Segments {
		base += d.Segments[i].Done
	}
	atomic.StoreInt64(&d.done, base)
	if d.Size > 0 && d.Resumable {
		d.runSegmented(ctx, client, segCount)
	} else {
		d.runSingle(ctx, client)
	}
}

func (d *Download) runSegmented(ctx context.Context, client *http.Client, segCount int) {
	if segCount < 1 {
		segCount = 1
	}
	d.mu.Lock()
	if len(d.Segments) == 0 {
		d.Segments = splitSegments(d.Size, segCount)
	}
	// Preallocate to the re-split ceiling so appending a split never moves
	// the backing array: the *Segment a worker holds stays valid all run.
	if cap(d.Segments) < maxSegs(segCount) {
		d.Segments = append(make([]Segment, 0, maxSegs(segCount)), d.Segments...)
	}
	d.mu.Unlock()
	f, err := os.OpenFile(d.partPath(), os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		d.setError(err)
		return
	}
	if fi, err := f.Stat(); err == nil && fi.Size() != d.Size {
		if err := f.Truncate(d.Size); err != nil {
			f.Close()
			d.setError(err)
			return
		}
	}
	var wg sync.WaitGroup
	// A worker pool keeps at most segCount connections busy. A resumed
	// download can hold more segments than segCount (re-splits persist),
	// so unfinished segments beyond the cap wait in pending. A worker
	// that finishes successfully hands its slot to the next pending
	// segment, or halves the largest remaining range when none wait.
	d.mu.Lock()
	var pending []int
	for i := range d.Segments {
		if !d.Segments[i].complete() {
			pending = append(pending, i)
		}
	}
	active := 0
	var launch func(idx int)
	launch = func(idx int) {
		active++
		wg.Add(1)
		go func() {
			defer wg.Done()
			split := false
			err := d.runSegment(ctx, client, f, &d.Segments[idx])
			d.mu.Lock()
			active--
			if err != nil && !errors.Is(err, context.Canceled) && d.runErr == nil {
				d.runErr = err
			}
			if ctx.Err() == nil {
				switch {
				case len(pending) > 0:
					ni := pending[0]
					pending = pending[1:]
					launch(ni)
				case err == nil && d.runErr == nil:
					if ni, ok := d.splitLargestLocked(segCount); ok {
						split = true
						launch(ni)
					}
				}
			}
			d.mu.Unlock()
			if split {
				// Persist the refined map so a crash resumes with it.
				d.saveState()
			}
		}()
	}
	for active < segCount && len(pending) > 0 {
		idx := pending[0]
		pending = pending[1:]
		launch(idx)
	}
	d.mu.Unlock()
	wg.Wait()
	f.Close()
	if errors.Is(d.firstErr(), errResourceChanged) && d.AudioURL == "" {
		// The server swapped the resource mid-download. Once, and only
		// once, drop all progress and fetch the new content from zero;
		// a second swap surfaces as an error instead of looping.
		d.mu.Lock()
		if !d.restarted && ctx.Err() == nil {
			d.restarted = true
			d.runErr = nil
			for i := range d.Segments {
				d.Segments[i].Done = 0
			}
			d.mu.Unlock()
			atomic.StoreInt64(&d.done, 0)
			d.saveState()
			d.runSegmented(ctx, client, segCount)
			return
		}
		d.mu.Unlock()
	}
	d.finish(ctx, client)
}

// runSegment fetches one segment with retries and backoff.
func (d *Download) runSegment(ctx context.Context, client *http.Client, f *os.File, seg *Segment) error {
	for attempt := 0; ; attempt++ {
		d.mu.Lock()
		complete := seg.complete()
		d.mu.Unlock()
		if complete {
			return nil
		}
		err := d.fetchRange(ctx, client, f, seg)
		if errors.Is(err, errPartialRange) {
			attempt--
			continue
		}
		if err == nil {
			return nil
		}
		if errors.Is(err, context.Canceled) || errors.Is(err, errResourceChanged) {
			return err
		}
		if attempt >= 5 {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(1<<attempt) * 500 * time.Millisecond):
		}
	}
}

// fetchRange streams one segment body to its offsets in the part file.
// A re-split may shrink seg.End mid-flight; the worker then stops at the
// new boundary and lets the new segment fetch the tail, never writing
// past the live End.
func (d *Download) fetchRange(ctx context.Context, client *http.Client, f *os.File, seg *Segment) error {
	d.mu.Lock()
	from := seg.Start + seg.Done
	reqEnd := seg.End
	d.mu.Unlock()
	if from > reqEnd {
		// A re-split took the whole tail between attempts: nothing to do.
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", from, reqEnd))
	// If-Range guards resume against the server replacing the file: a
	// validator that no longer matches makes the server answer 200 with
	// a full body. Weak ETags never match If-Range, so fall back to
	// Last-Modified there.
	d.mu.Lock()
	ifRange := d.ETag
	if strings.HasPrefix(ifRange, "W/") {
		ifRange = ""
	}
	if ifRange == "" {
		ifRange = d.LastMod
	}
	d.mu.Unlock()
	if ifRange != "" {
		req.Header.Set("If-Range", ifRange)
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK && ifRange != "" {
		d.adoptResource(resp.Header, resp.ContentLength)
		return errResourceChanged
	}
	if resp.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("server returned %d, expected 206", resp.StatusCode)
	}
	// The returned range must start exactly where we asked and the total
	// must match the probed size, or the part file would be stitched
	// from two different resources.
	var rStart, rEnd, rTotal int64
	if _, serr := fmt.Sscanf(resp.Header.Get("Content-Range"), "bytes %d-%d/%d", &rStart, &rEnd, &rTotal); serr != nil {
		return fmt.Errorf("bad Content-Range: %q", resp.Header.Get("Content-Range"))
	}
	d.mu.Lock()
	wantSize := d.Size
	d.mu.Unlock()
	if rStart != from || (wantSize > 0 && rTotal != wantSize) {
		if rTotal > 0 {
			d.adoptResource(resp.Header, rTotal)
		}
		return errResourceChanged
	}
	// Reject impossible response boundaries before touching the part file.
	// A server may return a smaller valid range; retry its remaining bytes.
	// reqEnd, not the live seg.End, is the ceiling: a re-split shrink must
	// not make an honest in-flight response look invalid.
	if rEnd < rStart || rEnd > reqEnd || rTotal <= rEnd {
		return fmt.Errorf("invalid Content-Range end: %q", resp.Header.Get("Content-Range"))
	}
	length := rEnd - rStart + 1
	if resp.ContentLength >= 0 && resp.ContentLength != length {
		return fmt.Errorf("range body length %d does not match declared %d", resp.ContentLength, length)
	}
	body := io.LimitReader(resp.Body, length)
	buf := make([]byte, 64*1024)
	off := from
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := d.limiter.Wait(ctx, int64(len(buf))); err != nil {
			return err
		}
		n, rerr := body.Read(buf)
		if n > 0 {
			// Write only up to the live End: a re-split may have handed
			// the tail to a new segment since this response began.
			d.mu.Lock()
			allow := seg.End - off + 1
			d.mu.Unlock()
			if allow <= 0 {
				return nil
			}
			chunk := buf[:n]
			if int64(n) > allow {
				chunk = buf[:allow]
			}
			wn, werr := f.WriteAt(chunk, off)
			if werr != nil {
				return werr
			}
			off += int64(wn)
			d.mu.Lock()
			seg.Done += int64(wn)
			complete := seg.complete()
			d.mu.Unlock()
			atomic.AddInt64(&d.done, int64(wn))
			d.maybeSaveState()
			if complete {
				return nil
			}
			if wn < n {
				// Stopped at the shrunk boundary; the new segment
				// fetches the rest.
				return nil
			}
		}
		if rerr == io.EOF {
			d.mu.Lock()
			complete := seg.complete()
			d.mu.Unlock()
			if !complete {
				if off == rEnd+1 {
					return errPartialRange
				}
				return io.ErrUnexpectedEOF
			}
			return nil
		}
		if rerr != nil {
			return rerr
		}
	}
}

// runSingle downloads without ranges: one stream, no cross-restart resume.
func (d *Download) runSingle(ctx context.Context, client *http.Client) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.URL, nil)
	if err != nil {
		d.setError(err)
		return
	}
	// Byte-exact body: no transparent gzip changing the bytes on disk.
	req.Header.Set("Accept-Encoding", "identity")
	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			d.setStatus(StatusPaused)
			return
		}
		d.setError(err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		d.setError(fmt.Errorf("server returned status %d", resp.StatusCode))
		return
	}
	if d.Size <= 0 && resp.ContentLength > 0 {
		// The probe saw an unknown or (wrongly) zero length; the GET's
		// real Content-Length gives the progress bar the true size.
		d.mu.Lock()
		d.Size = resp.ContentLength
		d.mu.Unlock()
	}
	f, err := os.OpenFile(d.partPath(), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		d.setError(err)
		return
	}
	buf := make([]byte, 64*1024)
	for {
		if ctx.Err() != nil {
			f.Close()
			d.setStatus(StatusPaused)
			return
		}
		if err := d.limiter.Wait(ctx, int64(len(buf))); err != nil {
			f.Close()
			d.setStatus(StatusPaused)
			return
		}
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				d.setError(werr)
				return
			}
			atomic.AddInt64(&d.done, int64(n))
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			d.setError(rerr)
			return
		}
	}
	f.Close()
	d.finish(ctx, client)
}

// finish renames the part file when everything arrived. A pair download
// (separate sound track) instead goes on to fetch the audio and merge.
func (d *Download) finish(ctx context.Context, client *http.Client) {
	if ctx.Err() != nil {
		d.setStatus(StatusPaused)
		d.saveState()
		return
	}
	if err := d.firstErr(); err != nil {
		d.setError(err)
		d.saveState()
		return
	}
	if d.Size > 0 && d.PairPhase == "" {
		var total int64
		d.mu.Lock()
		if len(d.Segments) == 0 {
			// Non-range streams have no segment records. Their received
			// byte count, not an empty segment sum, proves completeness.
			total = atomic.LoadInt64(&d.done)
		} else {
			for i := range d.Segments {
				total += d.Segments[i].Done
			}
		}
		d.mu.Unlock()
		if total < d.Size {
			d.setError(fmt.Errorf("incomplete: %d of %d bytes", total, d.Size))
			d.saveState()
			return
		}
	}
	if d.AudioURL != "" {
		// The video half is complete; fetch the sound track and merge.
		d.finishPair(ctx, client)
		return
	}
	if err := os.Rename(d.partPath(), filepath.Join(d.Dir, d.Filename)); err != nil {
		d.setError(err)
		return
	}
	_ = os.Remove(d.statePath())
	d.mu.Lock()
	d.Segments = nil
	d.mu.Unlock()
	d.setStatus(StatusDone)
	if d.Size > 0 {
		atomic.StoreInt64(&d.done, d.Size)
	}
}

// maybeSaveState persists segment progress at most twice a second.
func (d *Download) maybeSaveState() {
	d.mu.Lock()
	if time.Since(d.lastSave) < 500*time.Millisecond {
		d.mu.Unlock()
		return
	}
	d.lastSave = time.Now()
	d.mu.Unlock()
	d.saveState()
}

// saveState writes the resumable state file atomically. saveMu
// serializes writers: every goroutine shares one tmp path, so two
// concurrent saves without it could install a torn file.
func (d *Download) saveState() {
	d.saveMu.Lock()
	defer d.saveMu.Unlock()
	d.mu.Lock()
	snap := Download{
		ID: d.ID, URL: d.URL, Filename: d.Filename, Dir: d.Dir,
		Size: d.Size, ETag: d.ETag, LastMod: d.LastMod, Resumable: d.Resumable,
		Segments: append([]Segment(nil), d.Segments...),
		Status:   d.Status, Err: d.Err, Created: d.Created,
		AudioURL: d.AudioURL, AudioSize: d.AudioSize, PairPhase: d.PairPhase,
	}
	d.mu.Unlock()
	if snap.Status == StatusRunning {
		// On disk, running means interrupted: persist as paused without
		// touching the live status (mutating it would make PauseAll and
		// the UI think the download already stopped).
		snap.Status = StatusPaused
	}
	data, err := json.Marshal(&snap)
	if err != nil {
		return
	}
	tmp := d.statePath() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, d.statePath())
}

// queueFile is the persisted queue in the config directory.
func (m *Manager) queueFile() string { return filepath.Join(m.cfgDir, "queue.json") }

func (m *Manager) saveQueueLocked() {
	// The manager lock protects membership, not each runner's mutable
	// progress/status. Marshal independent snapshots under download locks.
	saved := make([]*Download, 0, len(m.list))
	for _, d := range m.list {
		d.mu.Lock()
		snap := &Download{
			ID: d.ID, URL: d.URL, Filename: d.Filename, Dir: d.Dir,
			Size: d.Size, ETag: d.ETag, LastMod: d.LastMod, Resumable: d.Resumable,
			Segments: append([]Segment(nil), d.Segments...),
			Status:   d.Status, Err: d.Err, Created: d.Created,
			AudioURL: d.AudioURL, AudioSize: d.AudioSize, PairPhase: d.PairPhase,
		}
		d.mu.Unlock()
		saved = append(saved, snap)
	}
	data, err := json.Marshal(saved)
	if err != nil {
		return
	}
	tmp := m.queueFile() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, m.queueFile())
}

func (m *Manager) load() error {
	data, err := os.ReadFile(m.queueFile())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var saved []*Download
	if err := json.Unmarshal(data, &saved); err != nil {
		// A torn or hand-edited queue must not kill the app: back it up
		// and start with an empty queue. Sidecar state files stay put.
		_ = os.Rename(m.queueFile(), m.queueFile()+".corrupt")
		return nil
	}
	for _, d := range saved {
		d.limiter = m.Limiter
		d.cfgDir = m.cfgDir
		if d.Status == StatusRunning {
			// Interrupted by app exit: resume automatically on launch.
			d.Status = StatusPaused
			d.autoResume = true
		}
		// The sidecar state file holds the freshest segment progress;
		// queue.json can lag behind it.
		if d.Status != StatusDone {
			if st, err := LoadState(d.statePath()); err == nil && st.ID == d.ID && len(st.Segments) > 0 {
				d.Segments = st.Segments
			}
		}
		var base int64
		if d.Status == StatusDone && d.Size > 0 {
			// finish() clears the segments, so progress of a completed
			// row is its full size, not the sum of nothing.
			base = d.Size
		} else {
			for i := range d.Segments {
				base += d.Segments[i].Done
			}
		}
		atomic.StoreInt64(&d.done, base)
		m.list = append(m.list, d)
		m.byID[d.ID] = d
	}
	return nil
}

// LoadState rebuilds a Download from its sidecar state file. Used by tests
// and by future crash recovery.
func LoadState(path string) (*Download, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var d Download
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, err
	}
	return &d, nil
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// engineSettings is the engine-owned persisted configuration.
type engineSettings struct {
	CategoryDirs bool `json:"category_dirs,omitempty"`
}

func engineSettingsFile(cfgDir string) string { return filepath.Join(cfgDir, "engine_settings.json") }

func loadEngineSettings(cfgDir string) engineSettings {
	var es engineSettings
	b, err := os.ReadFile(engineSettingsFile(cfgDir))
	if err == nil {
		_ = json.Unmarshal(b, &es)
	}
	return es
}

// SetCategoryDirs routes future downloads into per-category subfolders
// under the downloads directory. Existing downloads stay where they are.
func (m *Manager) SetCategoryDirs(on bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.catDirs = on
	b, _ := json.Marshal(engineSettings{CategoryDirs: on})
	_ = os.WriteFile(engineSettingsFile(m.cfgDir), b, 0o644)
}

// CategoryDirs reports whether per-category folders are enabled.
func (m *Manager) CategoryDirs() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.catDirs
}

// ProbeInfo looks at a URL the way a plain download would (no cookies, no
// login) and reports its size (-1 when unknown) and content type, without
// queueing anything. A status of 400 or above is an error.
func (m *Manager) ProbeInfo(ctx context.Context, rawurl string) (int64, string, error) {
	u, err := url.Parse(strings.TrimSpace(rawurl))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return -1, "", errors.New("invalid URL: must start with http:// or https://")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawurl, nil)
	if err != nil {
		return -1, "", err
	}
	req.Header.Set("Range", "bytes=0-0")
	resp, err := m.client.Do(req)
	if err != nil {
		return -1, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 && resp.StatusCode != http.StatusRequestedRangeNotSatisfiable {
		return -1, "", fmt.Errorf("server returned status %d", resp.StatusCode)
	}
	size := int64(-1)
	if resp.StatusCode == http.StatusPartialContent {
		var a, b, t int64
		if _, serr := fmt.Sscanf(resp.Header.Get("Content-Range"), "bytes %d-%d/%d", &a, &b, &t); serr == nil {
			size = t
		}
	} else if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable {
		size = 0
	} else if resp.ContentLength >= 0 {
		size = resp.ContentLength
	}
	return size, strings.ToLower(strings.TrimSpace(strings.SplitN(resp.Header.Get("Content-Type"), ";", 2)[0])), nil
}
