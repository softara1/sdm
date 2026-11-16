//go:build !windows

package ui

// Non-Windows builds retain the existing custom editor popup.
func nativeTextMenu(ar, selection, content bool) (int, bool) { return textCancel, false }
func nativeUndo()                                            {}
