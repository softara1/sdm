//go:build !windows

package ui

import "errors"

// pickFolder is a Windows-native dialog; other platforms get the typed
// path field only (the Windows build is what ships to users).
func pickFolder(startDir string) (string, error) {
	return "", errors.New("folder picker not available on this platform")
}
