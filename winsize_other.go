//go:build !windows

package main

// fitWindowSize: non-Windows builds keep the fixed defaults.
func fitWindowSize() (w, h, minW, minH float32) {
	return 940, 640, 720, 480
}

// ensureWindowFitsWorkArea is a Windows-only correction; no-op elsewhere.
func ensureWindowFitsWorkArea(title string) {}
