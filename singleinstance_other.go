//go:build !windows

package main

// ensureSingleInstance is a no-op outside Windows.
func ensureSingleInstance() {}
