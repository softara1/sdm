//go:build windows

package ui

import "syscall"

var (
	user32DLL       = syscall.NewLazyDLL("user32.dll")
	procMessageBeep = user32DLL.NewProc("MessageBeep")
)

// playCompletionSoundPlatform plays the Windows "Asterisk" notification
// sound (MB_ICONASTERISK). Pure syscall: the build stays CGO_ENABLED=0.
func playCompletionSoundPlatform() {
	_, _, _ = procMessageBeep.Call(0x40)
}
