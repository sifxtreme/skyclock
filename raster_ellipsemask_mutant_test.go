package main

import "testing"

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
