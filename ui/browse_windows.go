//go:build windows

package ui

import (
	"syscall"

	"github.com/TheTitanrain/w32"
)

// AppTitle is the main window title, kept as a fallback owner lookup only
// (see ownWindow for why the title is not the primary key).
const AppTitle = "منزّل Munazzil"

var procEnumWindows = syscall.NewLazyDLL("user32.dll").NewProc("EnumWindows")

// ownWindow finds our own top-level window by process ID via EnumWindows.
// Owning native dialogs by title lookup is fragile: the title follows the
// UI language, and a silent miss leaves the dialog OWNERLESS, so it can
// open behind the app and look like the … button did nothing (observed on
// the CI runner). The PID never changes with language.
func ownWindow() w32.HWND {
	pid := uint32(syscall.Getpid())
	var found w32.HWND
	cb := syscall.NewCallback(func(hwnd w32.HWND, _ uintptr) uintptr {
		_, p := w32.GetWindowThreadProcessId(hwnd)
		if uint32(p) == pid && w32.IsWindowVisible(hwnd) {
			found = hwnd
			return 0 // stop enumerating
		}
		return 1 // continue
	})
	procEnumWindows.Call(cb, 0)
	if found != 0 {
		return found
	}
	// Fallback: exact title match (kept for the unexpected case the
	// enumeration finds nothing).
	title, err := syscall.UTF16PtrFromString(AppTitle)
	if err != nil {
		return 0
	}
	return w32.FindWindowW(nil, title)
}

// pickFolder opens the native Windows folder browser (SHBrowseForFolder):
// the user picks any folder or drive with the mouse. CGO-free.
//
// The dialog is OWNED by our window (found by PID, not title) so it always
// opens in front of the app.
func pickFolder(startDir string) (string, error) {
	owner := ownWindow()
	dlgTitle, err := syscall.UTF16PtrFromString("اختر مجلد الحفظ")
	if err != nil {
		return "", err
	}
	display := make([]uint16, w32.MAX_PATH)
	bi := &w32.BROWSEINFO{
		Owner:       owner,
		DisplayName: &display[0],
		Title:       dlgTitle,
		Flags:       w32.BIF_RETURNONLYFSDIRS | w32.BIF_NEWDIALOGSTYLE,
	}
	pidl := w32.SHBrowseForFolder(bi)
	if pidl == 0 {
		return "", nil // cancelled
	}
	return w32.SHGetPathFromIDList(pidl), nil
}
