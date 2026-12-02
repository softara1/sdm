//go:build windows

package ui

import (
	"syscall"
	"time"
	"unsafe"
)

var (
	u32               = syscall.NewLazyDLL("user32.dll")
	pEnumWindows      = u32.NewProc("EnumWindows")
	pGetWindowTextW   = u32.NewProc("GetWindowTextW")
	pGetWindowPID     = u32.NewProc("GetWindowThreadProcessId")
	pSetWindowPos     = u32.NewProc("SetWindowPos")
	pSetForeground    = u32.NewProc("SetForegroundWindow")
	pShowWindow       = u32.NewProc("ShowWindow")
	pKeybdEvent       = u32.NewProc("keybd_event")
	pIsWindowVisible  = u32.NewProc("IsWindowVisible")
	popupRaisedHandle = map[uintptr]bool{}
)

// RaisePopups brings every popup window of this process to the very front
// and gives it focus. Windows normally refuses to let a background app steal
// the foreground, so the popup used to open hidden behind the browser. A
// synthetic Alt key press lifts that restriction, then the window is made
// topmost. It retries for a couple of seconds while the window is created.
func RaisePopups() {
	go func() {
		for i := 0; i < 20; i++ {
			raiseOnce()
			time.Sleep(150 * time.Millisecond)
		}
	}()
}

func raiseOnce() {
	pid := uint32(syscall.Getpid())
	cb := syscall.NewCallback(func(h uintptr, _ uintptr) uintptr {
		var wp uint32
		pGetWindowPID.Call(h, uintptr(unsafe.Pointer(&wp)))
		if wp != pid {
			return 1
		}
		if v, _, _ := pIsWindowVisible.Call(h); v == 0 {
			return 1
		}
		buf := make([]uint16, 128)
		n, _, _ := pGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), 128)
		if syscall.UTF16ToString(buf[:n]) != PopupTitle || popupRaisedHandle[h] {
			return 1
		}
		popupRaisedHandle[h] = true
		pShowWindow.Call(h, 9) // SW_RESTORE
		pKeybdEvent.Call(0x12, 0, 0, 0)
		pKeybdEvent.Call(0x12, 0, 2, 0)
		hwndTopmost := ^uintptr(0) // HWND_TOPMOST (-1)
		pSetWindowPos.Call(h, hwndTopmost, 0, 0, 0, 0, 0x0001|0x0002|0x0040)
		pSetForeground.Call(h)
		return 1
	})
	pEnumWindows.Call(cb, 0)
}
