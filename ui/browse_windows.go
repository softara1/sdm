//go:build windows

package ui

import (
	"syscall"

	"github.com/TheTitanrain/w32"
)

// AppTitle is the main window title, also used to find our own window
// handle so native dialogs can be owned by it (see pickFolder).
const AppTitle = "منزّل Munazzil"

// pickFolder opens the native Windows folder browser (SHBrowseForFolder):
// the user picks any folder or drive with the mouse. CGO-free.
//
// The dialog must be OWNED by our window: an ownerless BROWSEINFO (what
// generic dialog libraries use) can open behind the app, looking to the
// user like the … button did nothing.
func pickFolder(startDir string) (string, error) {
	title, err := syscall.UTF16PtrFromString(AppTitle)
	if err != nil {
		return "", err
	}
	owner := w32.FindWindowW(nil, title)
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
