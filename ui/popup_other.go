//go:build !windows

package ui

// RaisePopups is a Windows-only nicety (bring the popup to the front).
func RaisePopups() {}
