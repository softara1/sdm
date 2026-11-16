package engine

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MaxLinkListBytes = 1 << 20
const MaxLinkListEntries = 1000
const maxLinkBytes = 8192

// ParseLinkList reads an untrusted UTF-8 text list. It never contacts a host,
// reads a local path from the content, or accepts queue-state JSON. Errors
// identify the line, never echo potentially private URLs into logs or UI.
func ParseLinkList(r io.Reader) ([]string, error) {
	b, err := io.ReadAll(io.LimitReader(r, MaxLinkListBytes+1))
	if err != nil {
		return nil, errors.New("cannot read link list")
	}
	if len(b) > MaxLinkListBytes {
		return nil, errors.New("link list exceeds 1 MiB")
	}
	if !utf8.Valid(b) {
		return nil, errors.New("link list must be UTF-8 text")
	}
	s := strings.TrimPrefix(string(b), "\ufeff")
	scanner := bufio.NewScanner(strings.NewReader(s))
	scanner.Buffer(make([]byte, 4096), MaxLinkListBytes+1)
	var links []string
	seen := map[string]bool{}
	line := 0
	for scanner.Scan() {
		line++
		raw := strings.TrimSpace(scanner.Text())
		if raw == "" || strings.HasPrefix(raw, "#") {
			continue
		}
		if !validListURL(raw) {
			return nil, fmt.Errorf("invalid or unsupported URL on line %d", line)
		}
		if seen[raw] {
			continue
		}
		seen[raw] = true
		links = append(links, raw)
		if len(links) > MaxLinkListEntries {
			return nil, errors.New("link list exceeds 1000 unique URLs")
		}
	}
	if scanner.Err() != nil {
		return nil, errors.New("cannot read link list")
	}
	if len(links) == 0 {
		return nil, errors.New("link list is empty")
	}
	return links, nil
}

func validListURL(raw string) bool {
	if len(raw) > maxLinkBytes || strings.ContainsRune(raw, '\\') || strings.IndexFunc(raw, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) >= 0 {
		return false
	}
	u, e := url.ParseRequestURI(raw)
	if e != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Hostname() == "" || u.User != nil || u.Opaque != "" || strings.ContainsRune(raw, '#') {
		return false
	}
	return true
}

type LinkListExport struct {
	Text     string
	Included int
	Omitted  int
}

// ExportLinkList uses URLs only, never local paths, cookies, progress, file
// state or settings. Query strings, fragments and URL credentials are omitted
// as whole entries, not stripped into different potentially wrong URLs.
// A path itself may still be private: show a warning before sharing the list.
func ExportLinkList(items []Info) LinkListExport {
	out := LinkListExport{}
	seen := map[string]bool{}
	var b strings.Builder
	b.WriteString("# Munazzil HTTP/HTTPS links - review before sharing\n")
	for _, in := range items {
		raw := strings.TrimSpace(in.URL)
		u, e := url.Parse(raw)
		if !validListURL(raw) || e != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || out.Included >= MaxLinkListEntries || b.Len()+len(raw)+1 > MaxLinkListBytes {
			out.Omitted++
			continue
		}
		if seen[raw] {
			continue
		}
		seen[raw] = true
		b.WriteString(raw)
		b.WriteByte('\n')
		out.Included++
	}
	out.Text = b.String()
	return out
}
