//go:build windows

package main

import (
	"syscall"
	"time"
	"unsafe"

	"github.com/TheTitanrain/w32"
)

// winRECT mirrors the Win32 RECT for syscalls here.
type winRECT struct{ Left, Top, Right, Bottom int32 }

// workArea returns the primary screen's working area: the desktop minus
// the taskbar and any docked bars (SPI_GETWORKAREA).
func workArea() (winRECT, bool) {
	var r winRECT
	spi := syscall.NewLazyDLL("user32.dll").NewProc("SystemParametersInfoW")
	ret, _, _ := spi.Call(0x0030, 0, uintptr(unsafe.Pointer(&r)), 0)
	return r, ret != 0
}

// fitWindowSize returns the initial window size and minimum size in Dp,
// clamped so the whole window INCLUDING its frame fits the working area
// (screen minus taskbar) even with the cascade offset Windows gives new
// windows. A 940dp window at 100% scale plus a ~100px cascade origin used
// to overflow the right edge on 1024x768 (filename column cut off), and a
// height measured against the full screen pushed the footer under the
// taskbar.
func fitWindowSize() (w, h, minW, minH float32) {
	w, h, minW, minH = 940, 640, 720, 480
	user32 := syscall.NewLazyDLL("user32.dll")
	getDpi := user32.NewProc("GetDpiForSystem")
	getMetrics := user32.NewProc("GetSystemMetrics")
	dpi, _, _ := getDpi.Call()
	if dpi == 0 {
		dpi = 96
	}
	wa, ok := workArea()
	if !ok {
		return
	}
	scale := float32(dpi) / 96
	if scale <= 0 {
		scale = 1
	}
	// Window frame chrome around the client area (SM_CXSIZEFRAME=32,
	// SM_CYSIZEFRAME=33, SM_CYCAPTION=4), DPI-scaled like the client size.
	fx, _, _ := getMetrics.Call(32)
	fy, _, _ := getMetrics.Call(33)
	cap, _, _ := getMetrics.Call(4)
	frameW := float32(fx*2) / scale
	frameH := float32(fy*2+cap) / scale
	// Leave room for the cascade origin (~100px) so the default placement
	// itself stays inside the work area; ensureWindowFitsWorkArea corrects
	// any leftover overflow after creation.
	cascade := float32(110) / scale
	availW := (float32(wa.Right-wa.Left))/scale - frameW - cascade
	availH := (float32(wa.Bottom-wa.Top))/scale - frameH - cascade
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

// ensureWindowFitsWorkArea nudges the main window fully inside the working
// area when the default placement still overflows it (e.g. the footer
// landing under the taskbar on 768px-tall screens). Retries briefly because
// the window handle appears a moment after creation.
func ensureWindowFitsWorkArea(title string) {
	t, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return
	}
	user32 := syscall.NewLazyDLL("user32.dll")
	getRect := user32.NewProc("GetWindowRect")
	setPos := user32.NewProc("SetWindowPos")
	for i := 0; i < 24; i++ {
		hwnd := w32.FindWindowW(nil, t)
		if hwnd == 0 {
			time.Sleep(250 * time.Millisecond)
			continue
		}
		var r winRECT
		ret, _, _ := getRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&r)))
		wa, ok := workArea()
		if ret == 0 || !ok {
			return
		}
		nx, ny := r.Left, r.Top
		if r.Right > wa.Right {
			nx = wa.Right - (r.Right - r.Left)
		}
		if r.Bottom > wa.Bottom {
			ny = wa.Bottom - (r.Bottom - r.Top)
		}
		if nx < wa.Left {
			nx = wa.Left
		}
		if ny < wa.Top {
			ny = wa.Top
		}
		if nx != r.Left || ny != r.Top {
			// SWP_NOSIZE|SWP_NOZORDER|SWP_NOACTIVATE
			setPos.Call(uintptr(hwnd), 0, uintptr(int(nx)), uintptr(int(ny)), 0, 0, 0x0001|0x0004|0x0010)
		}
		return
	}
}
