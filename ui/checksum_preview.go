//go:build inputdiagnostic

package ui

// SetChecksumPreview supplies explicitly synthetic visual fixtures only.
func (u *UI) SetChecksumPreview(sum, expected string) {
	u.checksum = checksumUI{open: true, name: "ملف تجريبي طويل - preview-file.bin", id: "preview", sum: sum}
	u.checksum.expected.SingleLine = true
	u.checksum.expected.SetText(expected)
}
