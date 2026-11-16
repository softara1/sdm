//go:build windows

package main

import "syscall"

// fitWindowSize returns the initial window size and minimum size in Dp,
// clamped to the primary screen with margin for the taskbar and the
// cascade offset Windows gives new windows. Without the clamp a 940dp
// window at 100% scale plus a ~100px cascade origin overflows the right
// edge on 1024x768 screens (filename column cut off).
func fitWindowSize() (w, h, minW, minH float32) {
	w, h, minW, minH = 940, 640, 720, 480
	user32 := syscall.NewLazyDLL("user32.dll")
	getDpi := user32.NewProc("GetDpiForSystem")
	getMetrics := user32.NewProc("GetSystemMetrics")
	dpi, _, _ := getDpi.Call()
	if dpi == 0 {
		dpi = 96
	}
	cx, _, _ := getMetrics.Call(0) // SM_CXSCREEN
	cy, _, _ := getMetrics.Call(1) // SM_CYSCREEN
	if cx == 0 || cy == 0 {
		return
	}
	scale := float32(dpi) / 96
	if scale <= 0 {
		scale = 1
	}
	availW := float32(cx) / scale * 0.80
	availH := float32(cy) / scale * 0.80
	if availW < w {
		w = availW
	}
	if availH < h {
		h = availH
	}
	if minW > w {
		minW = w
	}
	if minH > h {
		minH = h
	}
	return
}
