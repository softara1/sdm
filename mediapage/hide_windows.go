//go:build windows

package mediapage

import (
	"os/exec"
	"syscall"
)

// hideConsole stops the helper tool from opening a console window. The app
// is a GUI program; without CREATE_NO_WINDOW every yt-dlp run flashes a
// black terminal in front of the user (reported on a real machine).
func hideConsole(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
}
