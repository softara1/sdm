//go:build windows

package ui

import (
	"runtime"
	"syscall"
	"unsafe"

	"github.com/TheTitanrain/w32"
)

var textUser32 = syscall.NewLazyDLL("user32.dll")

// nativeTextMenu is a real Windows HMENU. The OS owns its font, spacing,
// keyboard navigation, high contrast, placement and outside-click dismissal.
func nativeTextMenu(ar, selection, content bool) (int, bool) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	menu, _, _ := textUser32.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return textCancel, true
	}
	defer textUser32.NewProc("DestroyMenu").Call(menu)
	labels := []string{"Undo\tCtrl+Z", "Cut\tCtrl+X", "Copy\tCtrl+C", "Paste\tCtrl+V", "Delete\tDel", "Select all\tCtrl+A"}
	if ar {
		labels = []string{"تراجع\tCtrl+Z", "قص\tCtrl+X", "نسخ\tCtrl+C", "لصق\tCtrl+V", "حذف\tDel", "تحديد الكل\tCtrl+A"}
	}
	for i, label := range labels {
		cmd := i + 1
		if cmd == textCut || cmd == textSelectAll {
			textUser32.NewProc("AppendMenuW").Call(menu, 0x800, 0, 0)
		}
		flags := uintptr(0)
		if ((cmd == textCut || cmd == textCopy || cmd == textDelete) && !selection) || (cmd == textSelectAll && !content) {
			flags = 1
		}
		p, _ := syscall.UTF16PtrFromString(label)
		textUser32.NewProc("AppendMenuW").Call(menu, flags, uintptr(cmd), uintptr(unsafe.Pointer(p)))
	}
	x, y, ok := w32.GetCursorPos()
	if !ok {
		return textCancel, true
	}
	// Gio's rendering goroutine does not own the main HWND's message
	// thread. TrackPopupMenu must run with an owner created on this locked
	// thread, otherwise Windows returns 0 without displaying a menu.
	appOwner := ownWindow()
	class, _ := syscall.UTF16PtrFromString("STATIC")
	owner, _, _ := textUser32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(class)), 0, 0x80000000, uintptr(x), uintptr(y), 1, 1, 0, 0, 0, 0)
	if owner == 0 {
		return textCancel, true
	}
	defer textUser32.NewProc("DestroyWindow").Call(owner)
	textUser32.NewProc("ShowWindow").Call(owner, 5)
	textUser32.NewProc("SetForegroundWindow").Call(owner)
	cmd, _, _ := textUser32.NewProc("TrackPopupMenuEx").Call(menu, 0x100|0x80|0x2, uintptr(x), uintptr(y), owner, 0)
	// As documented by Windows, a benign posted message completes dismissal.
	textUser32.NewProc("PostMessageW").Call(owner, 0, 0, 0)
	textUser32.NewProc("SetForegroundWindow").Call(uintptr(appOwner))
	return int(cmd), true
}

func nativeUndo() {
	proc := textUser32.NewProc("keybd_event")
	proc.Call(0x11, 0, 0, 0)
	proc.Call('Z', 0, 0, 0)
	proc.Call('Z', 0, 2, 0)
	proc.Call(0x11, 0, 2, 0)
}
