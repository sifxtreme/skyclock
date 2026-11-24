package main

// A small Arabic shaper for the fixed prayer names: joining forms from the
// Presentation Forms-B block, returned in visual (left-to-right) order.
// Python used raqm; these names are the only Arabic text drawn.

type forms struct{ iso, fin, ini, med rune } // 0 = no such form

var arabicForms = map[rune]forms{
	'ء': {0xFE80, 0, 0, 0},
	'ا': {0xFE8D, 0xFE8E, 0, 0},
	'ب': {0xFE8F, 0xFE90, 0xFE91, 0xFE92},
	'ج': {0xFE9D, 0xFE9E, 0xFE9F, 0xFEA0},
	'ح': {0xFEA1, 0xFEA2, 0xFEA3, 0xFEA4},
	'ر': {0xFEAD, 0xFEAE, 0, 0},
	'ش': {0xFEB5, 0xFEB6, 0xFEB7, 0xFEB8},
	'ص': {0xFEB9, 0xFEBA, 0xFEBB, 0xFEBC},
	'ض': {0xFEBD, 0xFEBE, 0xFEBF, 0xFEC0},
	'ظ': {0xFEC5, 0xFEC6, 0xFEC7, 0xFEC8},
	'ع': {0xFEC9, 0xFECA, 0xFECB, 0xFECC},
	'غ': {0xFECD, 0xFECE, 0xFECF, 0xFED0},
	'ف': {0xFED1, 0xFED2, 0xFED3, 0xFED4},
	'ق': {0xFED5, 0xFED6, 0xFED7, 0xFED8},
	'ل': {0xFEDD, 0xFEDE, 0xFEDF, 0xFEE0},
	'م': {0xFEE1, 0xFEE2, 0xFEE3, 0xFEE4},
	'ه': {0xFEE9, 0xFEEA, 0xFEEB, 0xFEEC},
	'و': {0xFEED, 0xFEEE, 0, 0},
	'ى': {0xFEEF, 0xFEF0, 0, 0},
}

func joinsNext(r rune) bool { f, ok := arabicForms[r]; return ok && f.ini != 0 }
func joinsPrev(r rune) bool { f, ok := arabicForms[r]; return ok && f.fin != 0 }

// shapeArabic maps logical text to visual-order glyph runes.
func shapeArabic(s string) string {
	rs := []rune(s)
	out := make([]rune, len(rs))
	for i, r := range rs {
		f, ok := arabicForms[r]
		if !ok {
			out[i] = r
			continue
		}
		prev := i > 0 && joinsNext(rs[i-1])
		next := i+1 < len(rs) && joinsPrev(rs[i+1]) && f.ini != 0
		switch {
		case prev && next:
			out[i] = f.med
		case prev:
			out[i] = f.fin
		case next:
			out[i] = f.ini
		default:
			out[i] = r // the base code point is the isolated glyph in Baghdad
		}
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return string(out)
}
