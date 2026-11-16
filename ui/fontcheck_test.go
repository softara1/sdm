package ui

import (
	"testing"

	"gioui.org/font/opentype"
)

func TestCairoParses(t *testing.T) {
	if _, err := opentype.Parse(cairoTTF); err != nil {
		t.Fatalf("parse cairo: %v", err)
	}
}
