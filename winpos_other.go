//go:build !windows

package main

import "gioui.org/io/event"

func winHandle(event.Event) uintptr         { return 0 }
func winRect(uintptr) (x, y int32, ok bool) { return 0, 0, false }
func winMove(uintptr, int32, int32)         {}
