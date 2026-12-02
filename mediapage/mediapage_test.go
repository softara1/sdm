package mediapage

import (
	"strings"
	"testing"
)

func TestExprCoversEveryQuality(t *testing.T) {
	for _, q := range []string{QualityBest, Quality720, Quality480, Quality360, QualityAudio} {
		e, err := Expr(q)
		if err != nil || e == "" {
			t.Fatalf("Expr(%q) = %q, %v", q, e, err)
		}
		if !ValidQuality(q) {
			t.Fatalf("ValidQuality(%q) false", q)
		}
	}
	if _, err := Expr("4k"); err == nil {
		t.Fatal("Expr accepted an unknown quality")
	}
	if ValidQuality("4k") {
		t.Fatal("ValidQuality accepted 4k")
	}
}

func TestVideoExprsDemandSound(t *testing.T) {
	// A video selector that can pick a video-only (DASH) file would save a
	// silent movie. Every video expression must insist on an audio codec in
	// the same file before any plain fallback.
	for _, q := range []string{QualityBest, Quality720, Quality480, Quality360} {
		e, _ := Expr(q)
		if !strings.Contains(e, "acodec!=none") {
			t.Fatalf("Expr(%q) = %q can select a soundless file", q, e)
		}
	}
}

func TestParseInfoSingleFile(t *testing.T) {
	raw := []byte(`{"title":"Me at the zoo","ext":"mp4","url":"https://rr1---sn-x.googlevideo.com/videoplayback?x=1"}`)
	r, err := parseInfo(raw)
	if err != nil {
		t.Fatal(err)
	}
	if r.URL != "https://rr1---sn-x.googlevideo.com/videoplayback?x=1" {
		t.Fatalf("url %q", r.URL)
	}
	if r.Filename != "Me at the zoo.mp4" {
		t.Fatalf("filename %q", r.Filename)
	}
}

func TestParseInfoSeparateFormatsRefused(t *testing.T) {
	// 1080p on YouTube arrives as two files; without ffmpeg the app must
	// say so, not queue a soundless video.
	raw := []byte(`{"title":"Big Buck","ext":"mp4","requested_formats":[{"url":"https://v"},{"url":"https://a"}]}`)
	_, err := parseInfo(raw)
	if err == nil || err.Error() != "needs_merge" {
		t.Fatalf("err %v", err)
	}
}

func TestParseInfoRejectsNonHTTP(t *testing.T) {
	raw := []byte(`{"title":"x","ext":"mp4","url":"file:///etc/passwd"}`)
	if _, err := parseInfo(raw); err == nil {
		t.Fatal("accepted a non-http url")
	}
}

func TestParseInfoDefaults(t *testing.T) {
	r, err := parseInfo([]byte(`{"url":"https://example.com/v"}`))
	if err != nil {
		t.Fatal(err)
	}
	if r.Filename != "video.mp4" {
		t.Fatalf("filename %q", r.Filename)
	}
}

func TestSanitizeName(t *testing.T) {
	cases := map[string]string{
		`a/b\c:d*e?f"g<h>i|j`: "a b c d e f g h i j",
		"dot. ":               "dot",
		"  spaced   out  ":    "spaced out",
		"":                    "video",
		"...":                 "video",
	}
	for in, want := range cases {
		if got := SanitizeName(in); got != want {
			t.Errorf("SanitizeName(%q) = %q, want %q", in, got, want)
		}
	}
	long := strings.Repeat("a", 400)
	if got := SanitizeName(long); len(got) > 150 {
		t.Errorf("long name not capped: %d", len(got))
	}
	// Arabic titles pass through untouched.
	if got := SanitizeName("أغنية سودانية جميلة"); got != "أغنية سودانية جميلة" {
		t.Errorf("arabic title mangled: %q", got)
	}
}
