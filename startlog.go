// Startup diagnostics for Munazzil.
//
// Why this exists: every Windows failure so far came back as a screenshot
// of a black window with zero diagnostic content. This log turns the next
// startup failure into text the user can choose to send us.
//
// Hard rules (do not relax):
//   - Steps, error CODES, panic TYPE, and a path-stripped stack only.
//     Raw error/panic messages are never written: they can embed URLs
//     with query tokens, personal paths with spaces, or secrets, and no
//     sanitizer can promise to catch every shape.
//   - Nothing is sent anywhere; the file stays on the user's machine.
//   - The log lives in the config directory (already created by the
//     manager), never next to the exe — the exe folder may be read-only.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strings"
	"time"
)

var startlogFile *os.File

var (
	reURL      = regexp.MustCompile(`https?://\S+`)
	reWinLine  = regexp.MustCompile(`[^\n]*[A-Za-z]:[\\/][^\n]*`) // whole line, survives spaces
	reUnixHome = regexp.MustCompile(`/(home|Users|root)/\S+`)
)

// startlogInit opens (truncating) the startup log inside dir. Any failure
// is swallowed: diagnostics must never break the app itself.
func startlogInit(dir string) {
	_ = os.MkdirAll(dir, 0o755)
	f, err := os.Create(filepath.Join(dir, "munazzil-startup.log"))
	if err != nil {
		return
	}
	startlogFile = f
	startlogStep("start")
}

func startlogStep(name string) {
	if startlogFile == nil {
		return
	}
	fmt.Fprintf(startlogFile, "%s %s\n", time.Now().Format("15:04:05.000"), name)
}

// errCode classifies a startup error without keeping its text.
func errCode(err error) string {
	switch {
	case err == nil:
		return "none"
	case errors.Is(err, fs.ErrPermission) || errors.Is(err, os.ErrPermission):
		return "fs-permission"
	case errors.Is(err, fs.ErrNotExist) || errors.Is(err, os.ErrNotExist):
		return "fs-not-exist"
	case errors.Is(err, fs.ErrExist):
		return "fs-exist"
	}
	var fsErr *fs.PathError
	if errors.As(err, &fsErr) {
		return "fs-other"
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return "net-url"
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return "net"
	}
	return "other"
}

// scrubStack removes anything that could carry personal data out of a
// stack trace. Built with -trimpath, frames only carry module-relative
// paths like munazzil/ui/ui.go:123 — the filters are belt and braces.
func scrubStack(s string) string {
	s = reWinLine.ReplaceAllString(s, "<path-line>")
	s = reUnixHome.ReplaceAllString(s, "<path>")
	s = reURL.ReplaceAllString(s, "<url>")
	var b strings.Builder
	for _, ln := range strings.Split(s, "\n") {
		if strings.TrimSpace(ln) != "" {
			b.WriteString(ln)
			b.WriteByte('\n')
		}
		if b.Len() > 4000 {
			b.WriteString("<cut>\n")
			break
		}
	}
	return b.String()
}

// startlogError records a classified startup error and exits.
func startlogError(stage string, err error) {
	if startlogFile != nil {
		fmt.Fprintf(startlogFile, "%s FAIL %s: %s\n",
			time.Now().Format("15:04:05.000"), stage, errCode(err))
		startlogFile.Close()
	}
	os.Exit(3)
}

// startlogCrash records a panic: its TYPE and a scrubbed stack, never the
// panic value's text (it can embed URLs, file names, or secrets).
func startlogCrash(stage string, v any) {
	if startlogFile != nil {
		fmt.Fprintf(startlogFile, "%s PANIC %s: %T\n",
			time.Now().Format("15:04:05.000"), stage, v)
		fmt.Fprintf(startlogFile, "%s", scrubStack(string(debug.Stack())))
		startlogFile.Close()
	}
	os.Exit(3)
}
