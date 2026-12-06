package main

import "testing"

func TestClampiInRange(t *testing.T) {
	// A value strictly inside the range must be returned unchanged.
	// With the mutated guard `if v >= lo`, this wrongly returns lo.
	if got := clampi(5, 0, 10); got != 5 {
		t.Fatalf("clampi(5, 0, 10) = %d, want 5", got)
	}
}
