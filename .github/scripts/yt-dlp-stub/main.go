// yt-dlp stub for the windows-ytbadge CI run. It answers yt-dlp's -J with
// canned JSON pointing at the workflow's local test server, so the full
// chain (badge -> extension -> bridge -> resolver -> engine queue) runs
// end to end without the runner depending on YouTube's network behavior.
// It lives under .github so ordinary go builds ignore it.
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
		fmt.Printf("{\"id\":\"stub\",\"title\":\"Test Clip\",\"ext\":\"mp4\",\"url\":%q}\n", u)
		return
	}
	os.Exit(1)
}
