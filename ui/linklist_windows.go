//go:build windows

package ui

import (
	"fmt"
	"github.com/TheTitanrain/w32"
	"runtime"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

// pickLinkList uses a normal owned Unicode Windows file dialog. Native dialogs
// are thread-affine, so retain the OS thread for the call and its error check.
func pickLinkList(save bool) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	filter := utf16.Encode([]rune("Text files (*.txt)\x00*.txt\x00All files (*.*)\x00*.*\x00\x00"))
	name := make([]uint16, 32768)
	title := "استيراد قائمة روابط - Import links"
	flags := uint32(w32.OFN_EXPLORER | w32.OFN_NOCHANGEDIR | w32.OFN_PATHMUSTEXIST | w32.OFN_HIDEREADONLY)
	if save {
		title = "تصدير قائمة روابط - Export links"
		copy(name, syscall.StringToUTF16("munazzil-links.txt"))
		flags |= w32.OFN_OVERWRITEPROMPT
	} else {
		flags |= w32.OFN_FILEMUSTEXIST
	}
	title16, _ := syscall.UTF16PtrFromString(title)
	ext, _ := syscall.UTF16PtrFromString("txt")
	ofn := w32.OPENFILENAME{Owner: ownWindow(), Filter: &filter[0], File: &name[0], MaxFile: uint32(len(name)), Title: title16, Flags: flags, DefExt: ext}
	ofn.StructSize = uint32(unsafe.Sizeof(ofn))
	var ok bool
	if save {
		ok = w32.GetSaveFileName(&ofn)
	} else {
		ok = w32.GetOpenFileName(&ofn)
	}
	if !ok {
		if n := w32.CommDlgExtendedError(); n != 0 {
			return "", fmt.Errorf("file dialog failed (%d)", n)
		}
		return "", nil
	}
	return syscall.UTF16ToString(name), nil
}
