package main

import "testing"

// TestJoinsPrevCorrectness checks that joinsOnly returns false for characters
// that have no final form (fin == 0). The only such entry in arabicForms is 'ء'.
// With the bug `ok || f.fin != 0`, this would incorrectly return true.
func TestJoinsPrevCorrectness(t *testing.T) {
	// 'ء' has fin == 0, so joinsPrev must be false (it cannot join left).
	if got := joinsPrev('ء'); got {
		t.Errorf("joinsPrev('ء') = true, want false")
	}
}
