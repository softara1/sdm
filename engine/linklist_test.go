package engine

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestLinkListParse(t *testing.T) {
	got, e := ParseLinkList(strings.NewReader("\ufeff# comment\r\n https://example.test/ملف.zip \r\nhttps://example.test/a?token=local-only\nhttps://example.test/ملف.zip\n\nhttp://127.0.0.1/a"))
	if e != nil || len(got) != 3 || got[0] != "https://example.test/ملف.zip" || got[1] != "https://example.test/a?token=local-only" {
		t.Fatalf("parse: count=%d err=%v", len(got), e)
	}
}

func TestLinkListRejectsWithoutEchoing(t *testing.T) {
	for _, raw := range []string{"", "# empty", "ftp://example.test/a", "file:///C:/secret", "magnet:?xt=secret", "https://user:secret@example.test/a", "https://example.test/a#secret", "https:///secret", "https://example.test:bad/secret", "https://example.test/a secret", "https://example.test/\\secret", "https://example.test/a\x00secret", "[{\"url\":\"https://example.test/secret\"}]", string([]byte{0xff, 0xfe}), strings.Repeat("a", maxLinkBytes+1)} {
		got, e := ParseLinkList(strings.NewReader("https://example.test/valid\n" + raw))
		if raw == "" || raw == "# empty" {
			continue
		}
		if e == nil || got != nil {
			t.Fatalf("accepted invalid input, len=%d", len(raw))
		}
		if strings.Contains(e.Error(), "secret") {
			t.Fatal("error echoed private content")
		}
	}
	for _, raw := range []string{"", "# only a comment\n"} {
		if _, e := ParseLinkList(strings.NewReader(raw)); e == nil {
			t.Fatal("accepted empty list")
		}
	}
}

func TestLinkListBounds(t *testing.T) {
	if _, e := ParseLinkList(strings.NewReader(strings.Repeat("#", MaxLinkListBytes+1))); e == nil {
		t.Fatal("accepted oversized list")
	}
	var b strings.Builder
	for i := 0; i < MaxLinkListEntries+1; i++ {
		b.WriteString("https://example.test/")
		b.WriteString(strings.Repeat("a", i+1))
		b.WriteByte('\n')
	}
	if _, e := ParseLinkList(strings.NewReader(b.String())); e == nil {
		t.Fatal("accepted too many links")
	}
	if _, e := ParseLinkList(failingLinkReader{}); e == nil {
		t.Fatal("ignored reader error")
	}
}

type failingLinkReader struct{}

func (failingLinkReader) Read([]byte) (int, error) { return 0, errors.New("secret path") }

var _ io.Reader = failingLinkReader{}

func TestLinkListExportPrivacyAndRoundTrip(t *testing.T) {
	items := []Info{
		{URL: "https://example.test/ملف.zip", Dir: "C:/private", Filename: "private", Err: "private"},
		{URL: "https://example.test/ملف.zip"},
		{URL: "https://example.test/a?token=secret"},
		{URL: "https://example.test/a?"},
		{URL: "https://user:secret@example.test/a"},
		{URL: "https://example.test/a#secret"},
		{URL: "ftp://example.test/secret"},
		{URL: "http://example.test/b"},
	}
	out := ExportLinkList(items)
	if out.Included != 2 || out.Omitted != 5 {
		t.Fatalf("counts: %+v", out)
	}
	if strings.Contains(out.Text, "secret") || strings.Contains(out.Text, "private") {
		t.Fatal("exported sensitive field")
	}
	links, e := ParseLinkList(strings.NewReader(out.Text))
	if e != nil || len(links) != 2 || links[0] != items[0].URL || links[1] != items[7].URL {
		t.Fatal("round trip")
	}
}

func FuzzLinkList(f *testing.F) {
	for _, s := range []string{"https://example.test/a", "\ufeff# header\nhttp://localhost/ملف", "file:///secret", "https://example.test/?token=local"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		links, e := ParseLinkList(strings.NewReader(s))
		if e != nil {
			return
		}
		if len(links) > MaxLinkListEntries {
			t.Fatal("count bound")
		}
		for _, link := range links {
			if !validListURL(link) {
				t.Fatal("invalid accepted")
			}
		}
	})
}
