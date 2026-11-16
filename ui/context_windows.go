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
	owner := ownWindow()
	textUser32.NewProc("SetForegroundWindow").Call(uintptr(owner))
	cmd, _, _ := textUser32.NewProc("TrackPopupMenuEx").Call(menu, 0x100|0x80|0x2, uintptr(x), uintptr(y), uintptr(owner), 0)
	// As documented by Windows, a benign posted message completes dismissal.
	textUser32.NewProc("PostMessageW").Call(uintptr(owner), 0, 0, 0)
	return int(cmd), true
}

func nativeUndo() {
	proc := textUser32.NewProc("keybd_event")
	proc.Call(0x11, 0, 0, 0)
	proc.Call('Z', 0, 0, 0)
	proc.Call('Z', 0, 2, 0)
	proc.Call(0x11, 0, 2, 0)
}
