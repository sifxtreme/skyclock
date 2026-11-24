package main

import (
	"testing"
	"time"
)

// Python: random.seed(42); random.random() -> 0.6394267984578837, then 0.025010755222666936.
func TestMTMatchesPython(t *testing.T) {
	m := newMT(42)
	if got := m.random(); got != 0.6394267984578837 {
		t.Fatalf("first random = %v", got)
	}
	if got := m.random(); got != 0.025010755222666936 {
		t.Fatalf("second random = %v", got)
	}
}

// Both strings and times are what the Python clock (box, 2026-11-24 07:38) drew.
func TestHijriAndPrayersMatchPython(t *testing.T) {
	d := time.Date(2026, 11, 24, 12, 0, 0, 0, tz)
	if got := hijri(d); got != "14 Jumada al-Akhirah 1448" {
		t.Fatalf("hijri = %q", got)
	}
	want := map[string]string{"Fajr": "5:19", "Dhuhr": "11:39", "Asr": "2:24", "Maghrib": "4:48", "Isha": "5:57"}
	pr := prayerTimes(d)
	for k, w := range want {
		if got := fmtHour(pr[k]); got != w {
			t.Errorf("%s = %s, want %s", k, got, w)
		}
	}
	if len(monthStarts) != 158*12+1 {
		t.Fatalf("month table has %d entries", len(monthStarts))
	}
}

func TestShapeArabic(t *testing.T) {
	// الفجر: alef(initial, joins lam) ... visual order is reversed, so the isolated-looking
	// alef (right end) is last.
	got := []rune(shapeArabic("الفجر"))
	if len(got) != 5 || got[4] != 'ا' || got[0] != 0xFEAE {
		t.Fatalf("shaped = %U", got)
	}
}
