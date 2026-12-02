//go:build windows

package main

import (
	"syscall"
	"unsafe"

	"gioui.org/app"
	"gioui.org/io/event"
)

var (
	wpU32          = syscall.NewLazyDLL("user32.dll")
	wpSetWindowPos = wpU32.NewProc("SetWindowPos")
	wpGetWindowRec = wpU32.NewProc("GetWindowRect")
)

// winHandle returns the native window handle when e is the view event.
func winHandle(e event.Event) uintptr {
	if v, ok := e.(app.Win32ViewEvent); ok {
		return v.HWND
	}
	return 0
}

// winRect reads a window's screen position.
func winRect(h uintptr) (x, y int32, ok bool) {
	var r [4]int32
	rc, _, _ := wpGetWindowRec.Call(h, uintptr(unsafe.Pointer(&r[0])))
	return r[0], r[1], rc != 0
}

// winMove puts the window back at x,y without resizing (IDM's
// double-click on the panel restores its initial position).
func winMove(h uintptr, x, y int32) {
	const swpNoSize, swpNoZOrder, swpNoActivate = 0x1, 0x4, 0x10
	wpSetWindowPos.Call(h, 0, uintptr(x), uintptr(y), 0, 0, swpNoSize|swpNoZOrder|swpNoActivate)
}
