//go:build windows

package main

import (
	"os"
	"syscall"
	"unsafe"
)

const errorAlreadyExists = 183

// ensureSingleInstance exits with a friendly Arabic notice when another
// Munazzil instance is already running. Two instances share the same queue
// file in the config directory; running both would let the last save win.
func ensureSingleInstance() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	createMutex := kernel32.NewProc("CreateMutexW")
	name, _ := syscall.UTF16PtrFromString("MunazzilSingleInstance")
	h, _, err := createMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return // could not create the mutex; let the app run rather than block
	}
	if err != syscall.Errno(errorAlreadyExists) {
		return // we hold the mutex; single instance
	}
	user32 := syscall.NewLazyDLL("user32.dll")
	messageBox := user32.NewProc("MessageBoxW")
	title, _ := syscall.UTF16PtrFromString("منزّل Munazzil")
	msg, _ := syscall.UTF16PtrFromString("منزّل شغّال أصلاً.\nأقفل النسخة المفتوحة أولاً، بعدين شغّل النسخة الجديدة.")
	messageBox.Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x40|0x40000)
	os.Exit(0)
}
