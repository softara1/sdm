package ui

import (
	"testing"
	"time"
)

func TestParseClock(t *testing.T) {
	cases := []struct {
		in     string
		hh, mm int
		ok     bool
	}{
		{"14:30", 14, 30, true},
		{"0:00", 0, 0, true},
		{"23:59", 23, 59, true},
		{"7:05", 7, 5, true},
		{"24:00", 0, 0, false},
		{"10:60", 0, 0, false},
		{"1430", 0, 0, false},
		{"14:3", 0, 0, false},
		{"ab:30", 0, 0, false},
		{"", 0, 0, false},
		{"14:30:00", 0, 0, false},
	}
	for _, c := range cases {
		hh, mm, ok := parseClock(c.in)
		if ok != c.ok || (ok && (hh != c.hh || mm != c.mm)) {
			t.Errorf("parseClock(%q) = %d,%d,%v want %d,%d,%v", c.in, hh, mm, ok, c.hh, c.mm, c.ok)
		}
	}
}

func TestNextClock(t *testing.T) {
	now := time.Date(2026, 11, 16, 10, 0, 0, 0, time.Local)
	if got := nextClock(now, 14, 30); got.Day() != 16 || got.Hour() != 14 {
		t.Errorf("future time today: got %v", got)
	}
	if got := nextClock(now, 9, 59); got.Day() != 17 {
		t.Errorf("past time rolls to tomorrow: got %v", got)
	}
	if got := nextClock(now, 10, 0); got.Day() != 17 {
		t.Errorf("exact-now rolls to tomorrow: got %v", got)
	}
}
