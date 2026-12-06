package main

// Mutant tests from the night shift: each pins a behavior a code mutation once got past. One file per package
// (nightshift merges each new one in at install).

import (
	"testing"
)

// TestJoinsPrevCorrectness checks that joinsOnly returns false for characters
// that have no final form (fin == 0). The only such entry in arabicForms is 'ء'.
// With the bug `ok || f.fin != 0`, this would incorrectly return true.
func TestJoinsPrevCorrectness(t *testing.T) {
	// 'ء' has fin == 0, so joinsPrev must be false (it cannot join left).
	if got := joinsPrev('ء'); got {
		t.Errorf("joinsPrev('ء') = true, want false")
	}
}

func TestClampiInRange(t *testing.T) {
	// A value strictly inside the range must be returned unchanged.
	// With the mutated guard `if v >= lo`, this wrongly returns lo.
	if got := clampi(5, 0, 10); got != 5 {
		t.Fatalf("clampi(5, 0, 10) = %d, want 5", got)
	}
}

// ellipseMask must fill pixels at |dy| <= 1 (inside the ellipse). The mutant
// flips the guard to `<=` which skips the interior rows and leaves the center
// pixel unfilled.
func TestEllipseMaskFillsCenter(t *testing.T) {
	c := newCanvas(11, 11)
	m := c.ellipseMask(5, 5, 4, 4, 200)

	if got := m[5*11+5]; got != 200 {
		t.Fatalf("center pixel = %v, want 200", got)
	}
}
