// Package toolfetch downloads the external tools Munazzil needs (yt-dlp
// for resolving video pages, FFmpeg for merging separate video and audio
// files) from their official releases on first use, verifies each against
// a SHA-256 pinned in this source file, and caches it under the config
// directory. Nothing is bundled with the app and nothing runs before its
// hash matches, the same approach other free download managers take.
//
// The pinned versions are bumped deliberately, release by release, after a
// human checks the publisher's own checksum list. A tool that works keeps
// working; a stale pin only means new-site support lags until the next
// bump, never a silent swap to unverified bytes.
//
// © Sudan Net Team (فريق سودان نت). Independent code, no ads, no tracking.
package toolfetch

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Tool describes one fetchable binary.
type Tool struct {
	Name     string // short id used in the cache: "yt-dlp", "ffmpeg"
	Version  string // upstream version, for the sidecar record and messages
	URL      string // official release asset for this platform
	SHA256   string // pinned lowercase hex of the asset at URL
	ExeName  string // final cached file name, e.g. "yt-dlp.exe"
	ZipEntry string // entry suffix inside a zip asset; "" = the asset is the exe
}

// Pinned tool versions. URLs are the projects' own release servers only.
var (
	ytDlp = Tool{
		Name:    "yt-dlp",
		Version: "2026.11.23",
		ExeName: "yt-dlp.exe",
	}
	ffmpeg = Tool{
		Name:     "ffmpeg",
		Version:  "n8.1.4-3-gdda796fddf",
		ExeName:  "ffmpeg.exe",
		ZipEntry: "/bin/ffmpeg.exe",
	}
	// qjs is the QuickJS runtime yt-dlp uses for player challenges on
	// some sites. Small and optional: a fetch failure never blocks video.
	qjs = Tool{
		Name:    "qjs",
		Version: "v0.18.0",
		ExeName: "qjs.exe",
	}
)

func init() {
	switch runtime.GOOS {
	case "windows":
		ytDlp.URL = "https://github.com/yt-dlp/yt-dlp/releases/download/2026.11.23/yt-dlp.exe"
		ytDlp.SHA256 = "622ed48023cac1daa52a3bf3a6ac38f03514de214b5f0fa069389fd0f6d17e5c"
		ffmpeg.URL = "https://github.com/FFmpeg-Builds/FFmpeg-Builds/releases/download/autobuild-2026-12-04-12-45/ffmpeg-n8.1.4-3-gdda796fddf-win64-lgpl-8.1.zip"
		ffmpeg.SHA256 = "c4b0c8d8e1b90861be009c3596c9b6f14299ba4cf99c643e3198e5def5d4c1bb"
		qjs.URL = "https://github.com/quickjs-ng/quickjs/releases/download/v0.18.0/qjs-windows-x86_64.exe"
		qjs.SHA256 = "ff03398d74ea6e6bd3a8e58058f7003225abcac229d7d57775b7aaae812a49c7"
	case "linux":
		// Linux exists for the CI end-to-end test; the app ships for Windows.
		ytDlp.URL = "https://github.com/yt-dlp/yt-dlp/releases/download/2026.11.23/yt-dlp"
		ytDlp.SHA256 = "e8665ed64d6b9172773e812f891fb707a0cb1ee8d9ef4fc1acb00cabee4c5256"
		ytDlp.ExeName = "yt-dlp"
		ffmpeg.URL = ""
		ffmpeg.ExeName = "ffmpeg"
	case "darwin":
		ytDlp.URL = "https://github.com/yt-dlp/yt-dlp/releases/download/2026.11.23/yt-dlp_macos"
		ytDlp.SHA256 = "57654854886d0398a798895aadf5173e2749fbb5e249b9f3728022ab376e11fb"
		ytDlp.ExeName = "yt-dlp"
		ffmpeg.URL = ""
		ffmpeg.ExeName = "ffmpeg"
	}
}

// YtDlp returns the pinned yt-dlp spec for this platform.
func YtDlp() Tool { return ytDlp }

// FFmpeg returns the pinned FFmpeg spec for this platform.
func FFmpeg() Tool { return ffmpeg }

// QJS returns the pinned QuickJS spec for this platform.
func QJS() Tool { return qjs }

// ErrUnsupportedPlatform means no asset is pinned for this OS/arch.
var ErrUnsupportedPlatform = errors.New("no tool build for this platform")

// ErrHashMismatch means the downloaded bytes failed verification and were
// deleted. Nothing unverified is ever kept or run.
var ErrHashMismatch = errors.New("downloaded tool failed checksum verification")

// Dir is the cache folder for fetched tools.
func Dir(cfgDir string) string { return filepath.Join(cfgDir, "tools") }

// Path is where Ensure places the verified executable.
func Path(cfgDir string, t Tool) string { return filepath.Join(Dir(cfgDir), t.ExeName) }

type sidecar struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	SHA256  string `json:"sha256"`
}

// Cached returns the cached executable's path when a previous verified
// install is present, else "". Presence of the sidecar written after
// verification is the trust marker; a bare unknown file is re-verified.
func Cached(cfgDir string, t Tool) string {
	p := Path(cfgDir, t)
	st, err := os.Stat(p)
	if err != nil || st.IsDir() {
		return ""
	}
	sc := filepath.Join(Dir(cfgDir), t.Name+".json")
	b, err := os.ReadFile(sc)
	if err != nil {
		// File without its record: trust it only if its bytes still
		// match the pin (cheap for yt-dlp, slower for ffmpeg; both rare).
		if hashFile(p) == t.SHA256 {
			writeSidecar(cfgDir, t)
			return p
		}
		return ""
	}
	var s sidecar
	if json.Unmarshal(b, &s) != nil || s.Name != t.Name || s.SHA256 != t.SHA256 {
		return "" // stale pin: re-fetch so a bumped version replaces it
	}
	return p
}

func writeSidecar(cfgDir string, t Tool) {
	b, _ := json.Marshal(sidecar{Name: t.Name, Version: t.Version, SHA256: t.SHA256})
	_ = os.WriteFile(filepath.Join(Dir(cfgDir), t.Name+".json"), b, 0o600)
}

func hashFile(p string) string {
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Ensure returns the path of the verified tool, downloading it first when
// the cache has none. progress receives (bytes so far, total or -1) and
// may be nil. The download has a generous ceiling for slow connections;
// verification failure deletes every byte fetched.
func Ensure(ctx context.Context, cfgDir string, t Tool, progress func(done, total int64)) (string, error) {
	if p := Cached(cfgDir, t); p != "" {
		return p, nil
	}
	if t.URL == "" || t.SHA256 == "" {
		return "", ErrUnsupportedPlatform
	}
	if err := os.MkdirAll(Dir(cfgDir), 0o755); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.URL, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("server returned status %d", resp.StatusCode)
	}
	tmp := filepath.Join(Dir(cfgDir), t.Name+".download")
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	var read int64
	buf := make([]byte, 256*1024)
	verr := func() error {
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			n, rerr := resp.Body.Read(buf)
			if n > 0 {
				if _, werr := out.Write(buf[:n]); werr != nil {
					return werr
				}
				_, _ = h.Write(buf[:n])
				read += int64(n)
				if progress != nil {
					progress(read, resp.ContentLength)
				}
			}
			if rerr == io.EOF {
				break
			}
			if rerr != nil {
				return rerr
			}
		}
		return out.Close()
	}()
	if verr != nil {
		out.Close()
		os.Remove(tmp)
		return "", verr
	}
	if hex.EncodeToString(h.Sum(nil)) != strings.ToLower(t.SHA256) {
		os.Remove(tmp)
		return "", ErrHashMismatch
	}
	final := Path(cfgDir, t)
	if t.ZipEntry == "" {
		if err := os.Rename(tmp, final); err != nil {
			os.Remove(tmp)
			return "", err
		}
	} else {
		if err := extractZipEntry(tmp, t.ZipEntry, final); err != nil {
			os.Remove(tmp)
			return "", err
		}
		os.Remove(tmp)
	}
	_ = os.Chmod(final, 0o755)
	writeSidecar(cfgDir, t)
	return final, nil
}

// extractZipEntry writes the single entry whose name ends with suffix
// (e.g. "/bin/ffmpeg.exe") from zipPath to dst.
func extractZipEntry(zipPath, suffix, dst string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if !strings.HasSuffix(strings.ToLower(f.Name), strings.ToLower(suffix)) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		defer rc.Close()
		out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, rc)
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		return err
	}
	return fmt.Errorf("entry %q not found in archive", suffix)
}
