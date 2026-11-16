//go:build windows

package ui

import "github.com/sqweek/dialog"

// pickFolder opens the native Windows folder browser (SHBrowseForFolder):
// the user picks any folder or drive with the mouse. CGO-free.
func pickFolder(startDir string) (string, error) {
	return dialog.Directory().Title("اختر مجلد الحفظ").SetStartDir(startDir).Browse()
}
