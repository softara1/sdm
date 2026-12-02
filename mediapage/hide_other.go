//go:build !windows

package mediapage

import "os/exec"

// hideConsole is a no-op off Windows: only Windows pops a console window
// for a console-subsystem child of a GUI app.
func hideConsole(cmd *exec.Cmd) {}
