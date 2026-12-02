// yt-dlp stub for the windows CI runs. It answers yt-dlp's -J with canned
// JSON pointing at the workflow's local test server, so the full chain
// (badge -> extension -> bridge -> resolver -> engine queue) runs end to
// end without the runner depending on YouTube's network behavior.
// It lives under .github so ordinary go builds ignore it.
//
// Two answers:
//
//	-J without -f: the full formats table (the panel's list)
//	-J with -f ID: a single resolved file whose title carries the id, so
//	  queued rows are distinguishable in queue.json
package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	args := strings.Join(os.Args[1:], " ")
	if strings.Contains(args, "--version") {
		fmt.Println("2026.01.01-stub")
		return
	}
	if strings.Contains(args, "-J") {
		u := os.Getenv("MNZ_STUB_URL")
		if u == "" {
			u = "http://127.0.0.1:8125/video-send.mp4"
		}
		if !strings.Contains(args, "-f ") && !strings.HasSuffix(args, "-f") {
			// List mode: mixed rows like a real page - progressive mp4,
			// a video-only 1080p (merge, greyed), a ts variant, and audio.
			fmt.Printf(`{"id":"stub","title":"Test Clip","formats":[` +
				`{"format_id":"137","ext":"mp4","vcodec":"avc1.64","acodec":"none","height":1080,"tbr":3047},` +
				`{"format_id":"22","ext":"mp4","vcodec":"avc1.64","acodec":"mp4a","height":720,"tbr":2015,"filesize":19293798},` +
				`{"format_id":"18","ext":"mp4","vcodec":"avc1.42","acodec":"mp4a","height":360,"tbr":794,"filesize":9500000},` +
				`{"format_id":"91","ext":"ts","vcodec":"avc1.42","acodec":"mp4a","height":240,"tbr":418},` +
				`{"format_id":"140","ext":"m4a","vcodec":"none","acodec":"mp4a","tbr":128}` +
				`]}` + "\n")
			return
		}
		id := ""
		for i, a := range os.Args[1:] {
			if a == "-f" && i+2 <= len(os.Args[1:]) {
				id = os.Args[i+2]
			}
		}
		title := "Test Clip"
		// Panel picks send a bare format id (digits/letters/dash); quality
		// sends pass a selector expression. Only bare ids get a suffix, so
		// the queued names tell the rows apart.
		bare := id != ""
		for _, r := range id {
			if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '-' || r == '_' || r == '.') {
				bare = false
			}
		}
		if bare {
			switch id {
			case "best", "720", "480", "360", "audio":
			default:
				title = "Test Clip " + id
			}
		}
		fmt.Printf("{\"id\":\"stub\",\"title\":%q,\"ext\":\"mp4\",\"url\":%q}\n", title, u)
		return
	}
	os.Exit(1)
}
