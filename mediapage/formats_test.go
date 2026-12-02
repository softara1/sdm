package mediapage

import (
	"testing"
)

func TestParseFormats(t *testing.T) {
	raw := []byte(`{"id":"x","title":"Test Clip","formats":[
		{"format_id":"sb0","ext":"mhtml","vcodec":"none","acodec":"none"},
		{"format_id":"137","ext":"mp4","vcodec":"avc1.64","acodec":"none","height":1080,"tbr":3047},
		{"format_id":"248","ext":"webm","vcodec":"vp9","acodec":"none","height":1080,"tbr":2500},
		{"format_id":"22","ext":"mp4","vcodec":"avc1.64","acodec":"mp4a","height":720,"tbr":2015,"filesize":19000000},
		{"format_id":"22dup","ext":"mp4","vcodec":"avc1.64","acodec":"mp4a","height":720,"tbr":1500},
		{"format_id":"18","ext":"mp4","vcodec":"avc1.42","acodec":"mp4a","height":360,"tbr":794,"filesize_approx":9500000},
		{"format_id":"91","ext":"ts","vcodec":"avc1","acodec":"mp4a","height":240,"tbr":418},
		{"format_id":"140","ext":"m4a","vcodec":"none","acodec":"mp4a","tbr":128}
	]}`)
	res, err := parseFormats(raw)
	if err != nil {
		t.Fatal(err)
	}
	if res.Title != "Test Clip" {
		t.Fatalf("title %q", res.Title)
	}
	// storyboard dropped, 720p mp4 deduped to one row
	if len(res.Formats) != 6 {
		t.Fatalf("rows: %+v", res.Formats)
	}
	// best video first: 1080p rows (both merge rows, mp4 before webm by tbr)
	if res.Formats[0].ID != "137" || !res.Formats[0].Merge || res.Formats[0].Height != 1080 {
		t.Fatalf("row0: %+v", res.Formats[0])
	}
	// progressive 720p kept, higher tbr of the two variants, downloadable
	if res.Formats[2].ID != "22" || res.Formats[2].Merge || res.Formats[2].Audio || res.Formats[2].Size != 19000000 {
		t.Fatalf("row2: %+v", res.Formats[2])
	}
	// audio-only last, downloadable as-is
	last := res.Formats[len(res.Formats)-1]
	if last.ID != "140" || !last.Audio || last.Merge {
		t.Fatalf("audio row: %+v", last)
	}
	// approximate size used when exact is missing
	if res.Formats[3].Size != 9500000 {
		t.Fatalf("approx size: %+v", res.Formats[3])
	}
}

func TestParseFormatsEmpty(t *testing.T) {
	if _, err := parseFormats([]byte(`{"title":"x","formats":[]}`)); err == nil {
		t.Fatal("no formats must be an error")
	}
	if _, err := parseFormats([]byte(`junk`)); err == nil {
		t.Fatal("unreadable output must be an error")
	}
}

func TestValidFormatID(t *testing.T) {
	for id, want := range map[string]bool{
		"22": true, "137": true, "hls-1234": true, "dash_1.2": true,
		"": false, "22;rm": false, "22 --exec": false, "a b": false,
	} {
		if got := validFormatID(id); got != want {
			t.Fatalf("validFormatID(%q)=%v want %v", id, got, want)
		}
	}
}
