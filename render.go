package main

// The 800x480 sky clock image. Mirrors the Python render(): drawn at 2x,
// then shrunk with Lanczos.

import (
	_ "embed"
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const (
	W, H, S              = 800, 480, 2
	duhaAfterSunriseMin  = 15 // ISOC duhaOffset
	endingMin, urgentMin = 20, 5
)

const (
	avenirPath = "/System/Library/Fonts/Avenir Next.ttc"
	arabicPath = "/System/Library/Fonts/Supplemental/Baghdad.ttc"
)

var arabicNames = map[string]string{
	"Fajr": "الفجر", "Sunrise": "الشروق", "Dhuhr": "الظهر", "Asr": "العصر",
	"Maghrib": "المغرب", "Isha": "العشاء", "Duha": "الضحى",
}

type skyStop struct {
	a             float64
	zen, mid, hor rgb
}

var skyStops = []skyStop{
	{-90, rgb{5, 8, 22}, rgb{8, 12, 30}, rgb{14, 18, 42}},
	{-18, rgb{6, 9, 26}, rgb{10, 14, 36}, rgb{18, 22, 50}},
	{-12, rgb{10, 14, 40}, rgb{20, 26, 62}, rgb{46, 42, 80}},
	{-9, rgb{14, 20, 56}, rgb{34, 40, 86}, rgb{92, 66, 100}},
	{-6, rgb{22, 30, 80}, rgb{68, 60, 112}, rgb{178, 96, 104}},
	{-3, rgb{34, 46, 106}, rgb{118, 86, 132}, rgb{236, 122, 92}},
	{0, rgb{44, 62, 126}, rgb{150, 110, 142}, rgb{250, 144, 88}},
	{3, rgb{54, 86, 152}, rgb{150, 142, 172}, rgb{250, 172, 112}},
	{8, rgb{60, 106, 182}, rgb{128, 156, 202}, rgb{245, 202, 150}},
	{15, rgb{50, 116, 202}, rgb{98, 160, 222}, rgb{196, 214, 228}},
	{30, rgb{40, 112, 206}, rgb{80, 152, 226}, rgb{166, 206, 236}},
	{90, rgb{34, 104, 200}, rgb{70, 144, 222}, rgb{150, 198, 236}},
}

func lerp(a, b rgb, t float64) rgb {
	var o rgb
	for i := range o {
		o[i] = int(float64(a[i]) + float64(b[i]-a[i])*t)
	}
	return o
}

func skyColours(alt float64) (rgb, rgb, rgb) {
	for i := 0; i+1 < len(skyStops); i++ {
		s0, s1 := skyStops[i], skyStops[i+1]
		if s0.a <= alt && alt <= s1.a {
			f := (alt - s0.a) / (s1.a - s0.a)
			return lerp(s0.zen, s1.zen, f), lerp(s0.mid, s1.mid, f), lerp(s0.hor, s1.hor, f)
		}
	}
	l := skyStops[len(skyStops)-1]
	return l.zen, l.mid, l.hor
}

func glowStrength(alt float64) float64 {
	if alt >= 12 || alt <= -10 {
		return 0
	}
	if alt >= 0 {
		return 0.6 * (1 - alt/12)
	}
	return 0.6 * (1 + alt/10)
}

func luminance(c rgb) float64 {
	return 0.2126*float64(c[0]) + 0.7152*float64(c[1]) + 0.0722*float64(c[2])
}

// ---------- fonts ----------

type fontKey struct {
	arabic bool
	size   int
	bold   bool
}

type fonts struct {
	avenir, baghdad *opentype.Collection
	faces           map[fontKey]font.Face
}

func loadFonts() (*fonts, error) {
	f := &fonts{faces: map[fontKey]font.Face{}}
	for _, p := range []struct {
		path string
		dst  **opentype.Collection
	}{{avenirPath, &f.avenir}, {arabicPath, &f.baghdad}} {
		b, err := os.ReadFile(p.path)
		if err != nil {
			return nil, err
		}
		if *p.dst, err = opentype.ParseCollection(b); err != nil {
			return nil, fmt.Errorf("%s: %w", p.path, err)
		}
	}
	return f, nil
}

// face: size is in 1x pixels, as in Python's font(size, bold). Note the Python
// picks Avenir Next ttc index 0 for "regular" and 2 for "bold"; on this macOS
// index 0 is actually Bold and 2 is Demi Bold. Kept as is: same look.
func (f *fonts) face(size int, bold bool) font.Face {
	k := fontKey{false, size, bold}
	if fc, ok := f.faces[k]; ok {
		return fc
	}
	idx := 0
	if bold {
		idx = 2
	}
	ft, err := f.avenir.Font(idx)
	if err != nil {
		panic(err)
	}
	fc, err := opentype.NewFace(ft, &opentype.FaceOptions{Size: float64(size * S), DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		panic(err)
	}
	f.faces[k] = fc
	return fc
}

func (f *fonts) arabicFace(size int) font.Face {
	k := fontKey{true, size, false}
	if fc, ok := f.faces[k]; ok {
		return fc
	}
	ft, err := f.baghdad.Font(0)
	if err != nil {
		panic(err)
	}
	fc, err := opentype.NewFace(ft, &opentype.FaceOptions{Size: float64(size * S), DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		panic(err)
	}
	f.faces[k] = fc
	return fc
}

func textLength(fc font.Face, s string) float64 {
	return float64(font.MeasureString(fc, s)) / 64
}

// text draws s with its top-left (ascender line) at (x, y), like PIL's "la" anchor.
func (c *canvas) text(fc font.Face, x, y float64, s string, col rgb) {
	asc := math.Ceil(float64(fc.Metrics().Ascent) / 64)
	d := font.Drawer{
		Dst:  c.img,
		Src:  imageUniform(col),
		Face: fc,
		Dot:  fixed.Point26_6{X: fixed.Int26_6(math.Round(x * 64)), Y: fixed.Int26_6(math.Round((y + asc) * 64))},
	}
	d.DrawString(s)
}

// ---------- time formatting ----------

func fmtHour(h float64) string {
	h = fmod(h, 24)
	hh := int(h)
	mm := int(math.RoundToEven((h - float64(hh)) * 60))
	if mm == 60 {
		hh, mm = hh+1, 0
	}
	h12 := hh % 12
	if h12 == 0 {
		h12 = 12
	}
	return fmt.Sprintf("%d:%02d", h12, mm)
}

func ampm(h float64) string {
	if fmod(h, 24) < 12 {
		return "AM"
	}
	return "PM"
}

func durText(h float64) string {
	m := int(math.Max(0, math.Ceil(h*60-1e-9)))
	if m >= 60 {
		return fmt.Sprintf("%d h %02d m", m/60, m%60)
	}
	return fmt.Sprintf("%d min", m)
}

// wallAt is midnight of d plus h hours on the wall clock (Python aware-datetime arithmetic).
func wallAt(d time.Time, h float64) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, int(math.Round(h*3600e9)), tz)
}

// ---------- render ----------

func (f *fonts) render(now time.Time) *canvasResult {
	now = now.In(tz)
	today := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, tz)
	pr := prayerTimes(today)
	hour := float64(now.Hour()) + float64(now.Minute())/60 + float64(now.Second())/3600
	alt := sunAltitude(now)
	top, mid, hor := skyColours(alt)
	ink := rgb{255, 255, 255}
	if luminance(top) >= 150 {
		ink = rgb{14, 24, 48}
	}
	soft := lerp(ink, top, 0.3)
	rowBg := lerp(mid, hor, 0.8)
	rowInk := rgb{255, 255, 255}
	if luminance(rowBg) >= 165 {
		rowInk = rgb{14, 24, 48}
	}
	rowSoft := lerp(rowInk, rowBg, 0.3)

	c := newCanvas(W*S, H*S)
	for y := 0; y < H*S; y++ {
		fr := float64(y) / float64(H*S)
		var col rgb
		if fr < 0.5 {
			col = lerp(top, mid, fr/0.5)
		} else {
			col = lerp(mid, hor, math.Pow((fr-0.5)/0.5, 0.8))
		}
		c.hline(y, col)
	}

	// Sun-side glow
	if g := glowStrength(alt); g > 0 {
		gx := 40*S + float64(W*S-80*S)*(hour/24)
		gy := float64(345 * S)
		m := c.ellipseMask(gx, gy, 330*S, 170*S, float32(int(255*g)))
		gaussBlur(m, c.w, c.h, 90*S)
		warm := lerp(rgb{255, 214, 150}, rgb{255, 120, 80}, math.Min(1, math.Max(0, (6-alt)/10)))
		c.maskOver(m, warm)
	}

	// stars, faded by darkness
	if alt < -6 {
		rnd := newMT(uint32(ordinal(today)))
		k := math.Min(1, (-6-alt)/10)
		for i := 0; i < 140; i++ {
			x, y := rnd.uniform(0, W*S), rnd.uniform(0, 300*S)
			b := int(rnd.uniform(90, 230) * k)
			r := 1.0
			if rnd.choiceOf4() == 3 {
				r = 2
			}
			r = r * S / 2
			c.ellipse(x-r, y-r, x+r, y+r, lerp(top, rgb{255, 255, 240}, float64(b)/255))
		}
	}

	// ---- next prayer ----
	order := []string{"Fajr", "Dhuhr", "Asr", "Maghrib", "Isha"}
	nxt, nxtT := "", 0.0
	for _, p := range order {
		if pr[p] > hour {
			nxt, nxtT = p, pr[p]
			break
		}
	}
	tomorrow := prayerTimes(today.AddDate(0, 0, 1))
	yesterday := prayerTimes(today.AddDate(0, 0, -1))
	if nxt == "" {
		nxt, nxtT = "Fajr", tomorrow["Fajr"]+24
	}
	mins := int(math.RoundToEven((nxtT - hour) * 60))
	left := fmt.Sprintf("%d min", mins)
	if mins >= 60 {
		left = fmt.Sprintf("%d h %02d m", mins/60, mins%60)
	}

	duha := pr["Sunrise"] + duhaAfterSunriseMin/60.0
	var cur string
	var curT float64
	switch {
	case hour < pr["Fajr"]:
		cur, curT = "Isha", yesterday["Isha"]
	case hour < pr["Sunrise"]:
		cur, curT = "Fajr", pr["Fajr"]
	case hour < duha:
		cur, curT = "Sunrise", pr["Sunrise"]
	case hour < pr["Dhuhr"]:
		cur, curT = "Duha", duha
	default:
		for _, p := range order {
			if pr[p] <= hour {
				cur, curT = p, pr[p]
			}
		}
	}
	var curSub string
	switch cur {
	case "Sunrise":
		curSub = fmt.Sprintf("Duha from %s %s", fmtHour(duha), ampm(duha))
	case "Duha":
		curSub = fmt.Sprintf("since %s %s  ·  optional", fmtHour(curT), ampm(curT))
	default:
		curSub = fmt.Sprintf("since %s %s", fmtHour(curT), ampm(curT))
	}

	M := float64(40 * S)
	fS := float64(S)
	// header
	c.text(f.face(22, true), M, 30*fS, now.Format("Monday, January ")+itoa(now.Day()), ink)
	hijriDay := today
	if hour >= pr["Maghrib"] {
		hijriDay = today.AddDate(0, 0, 1)
	}
	c.text(f.face(18, false), M, 60*fS, hijri(hijriDay), soft)
	clock := now.Format("3:04")
	cf := f.face(54, true)
	cw := textLength(cf, clock)
	c.text(cf, float64(W*S)-M-cw-44*fS, 18*fS, clock, ink)
	c.text(f.face(18, true), float64(W*S)-M-38*fS, 52*fS, now.Format("PM"), soft)

	// ---- hero ----
	dark := luminance(top) < 150
	pick := func(a, b rgb) rgb {
		if dark {
			return a
		}
		return b
	}
	gold := pick(rgb{255, 196, 92}, rgb{150, 96, 10})
	amber := pick(rgb{255, 176, 64}, rgb{176, 96, 0})
	red := pick(rgb{255, 96, 80}, rgb{190, 40, 30})
	ends := map[string]float64{"Fajr": pr["Sunrise"], "Dhuhr": pr["Asr"], "Asr": pr["Maghrib"], "Maghrib": pr["Isha"]}
	if hour < pr["Fajr"] {
		ends["Isha"] = pr["Fajr"]
	} else {
		ends["Isha"] = tomorrow["Fajr"] + 24
	}
	curStart := curT
	if cur == "Isha" && hour < pr["Fajr"] {
		curStart = curT - 24
	}

	nameLine := func(x, y float64, name string, size int, col rgb, maxW float64) {
		nf := f.face(size, true)
		c.text(nf, x-2*fS, y, name, col)
		nw := textLength(nf, name)
		if ar, ok := arabicNames[name]; ok {
			af := f.arabicFace(int(float64(size) * 0.62))
			sh := shapeArabic(ar)
			if nw+16*fS+textLength(af, sh) < maxW {
				c.text(af, x+nw+16*fS, y+float64(size)*0.27*fS, sh, soft)
			}
		}
	}

	heroW, sideX := float64(470*S), M+float64(500*S)
	sideW := float64(W*S) - M - sideX
	if endT, ok := ends[cur]; ok {
		remain := endT - hour
		frac := math.Min(1, math.Max(0, (hour-curStart)/(endT-curStart)))
		var stateCol *rgb
		label := "NOW"
		isAmber := false
		switch {
		case remain*60 <= urgentMin:
			stateCol, label = &red, "NOW · "+strings.ToUpper(cur)+" ENDS SOON"
		case remain*60 <= endingMin:
			stateCol, label, isAmber = &amber, "NOW · "+strings.ToUpper(cur)+" ENDING", true
		}
		labelCol := soft
		if stateCol != nil {
			labelCol = ink
		}
		c.text(f.face(16, true), M, 106*fS, label, labelCol)
		nameLine(M, 120*fS, cur, 72, ink, heroW)
		sf := f.face(24, true)
		leftTxt, untilTxt := durText(remain)+" left", fmt.Sprintf("until %s %s", fmtHour(endT), ampm(endT))
		if stateCol != nil {
			badge, badgeInk := rgb{226, 64, 52}, rgb{255, 255, 255}
			if isAmber {
				badge, badgeInk = rgb{255, 176, 64}, rgb{20, 16, 12}
			}
			tw := textLength(sf, leftTxt)
			c.roundRect(M-8*fS, 200*fS, M+tw+8*fS, 234*fS, 10*fS, badge)
			c.text(sf, M, 203*fS, leftTxt, badgeInk)
			c.text(sf, M+tw+22*fS, 203*fS, untilTxt, ink)
		} else {
			c.text(sf, M, 204*fS, leftTxt+"  ·  "+untilTxt, ink)
		}
		// draining bar
		bx, by, bw, bh := M, 242*fS, heroW-30*fS, 7*fS
		c.roundRect(bx, by, bx+bw, by+bh, float64(int(bh)/2), lerp(top, ink, 0.18))
		leftPx := bw * (1 - frac)
		if leftPx > bh {
			bar := lerp(top, ink, 0.75)
			if stateCol != nil {
				bar = rgb{226, 64, 52}
				if isAmber {
					bar = rgb{255, 176, 64}
				}
			}
			c.roundRect(bx+bw-leftPx, by, bx+bw, by+bh, float64(int(bh)/2), bar)
		}
		// side: next prayer, small
		c.text(f.face(16, true), sideX, 106*fS, "NEXT", gold)
		nameLine(sideX, 124*fS, nxt, 40, ink, sideW)
		c.text(f.face(19, true), sideX, 178*fS, fmt.Sprintf("%s %s  ·  in %s", fmtHour(nxtT), ampm(nxtT), left), soft)
	} else {
		c.text(f.face(16, true), M, 106*fS, "NEXT", gold)
		nameLine(M, 120*fS, nxt, 72, ink, heroW)
		c.text(f.face(24, true), M, 204*fS, fmt.Sprintf("in %s  ·  %s %s", left, fmtHour(nxtT), ampm(nxtT)), ink)
		c.text(f.face(16, true), sideX, 106*fS, "NOW", soft)
		nameLine(sideX, 124*fS, cur, 40, lerp(ink, top, 0.15), sideW)
		c.text(f.face(19, true), sideX, 178*fS, curSub, soft)
	}

	// moon (top right, under the clock) when the sun is down
	if alt < -2 {
		lit, waxing := moonPhase(now)
		r := 16 * S
		cx, cy := float64(W*S)-M-cw-44*fS-34*fS, 50*fS
		k := 1 - 2*lit
		c.ellipse(cx-float64(r), cy-float64(r), cx+float64(r), cy+float64(r), lerp(top, rgb{244, 240, 220}, 0.12))
		for yy := -r; yy <= r; yy++ {
			w := math.Sqrt(math.Max(0, float64(r*r-yy*yy)))
			x0, x1 := -w, -k*w
			if waxing {
				x0, x1 = k*w, w
			}
			if x1 > x0 {
				c.fillPolys([][]pt{{{cx + x0, cy + float64(yy)}, {cx + x1, cy + float64(yy)}, {cx + x1, cy + float64(yy) + 1}, {cx + x0, cy + float64(yy) + 1}}}, rgb{244, 240, 220}, 255)
			}
		}
	}

	// ---- 24 h sky band ----
	bx0, bx1 := M, float64(W*S)-M
	byH, amp := float64(345*S), float64(112*S)
	X := func(h float64) float64 { return bx0 + (bx1-bx0)*(h/24) }
	Y := func(a float64) float64 {
		k := 0.35
		if a > 0 {
			k = 1
		}
		return byH - a/90*amp*k
	}
	var pts []pt
	for i := 0; i <= 24*12; i++ {
		h := float64(i) / 12
		pts = append(pts, pt{X(h), Y(sunAltitude(wallAt(today, h)))})
	}
	fill := make([]pt, 0, len(pts)+2)
	for _, p := range pts {
		fill = append(fill, pt{p.x, math.Min(p.y, byH)})
	}
	fill = append(fill, pt{bx1, byH}, pt{bx0, byH})
	c.polygon(fill, rgb{255, 240, 200}, 70)
	c.stroke([]pt{{bx0, byH}, {bx1, byH}}, fS, lerp(hor, ink, 0.45))
	c.stroke(pts, 2*fS, lerp(hor, ink, 0.75))

	// prayer ticks on the curve
	for _, name := range prayerOrder {
		h := pr[name]
		x, y := X(h), Y(sunAltitude(wallAt(today, h)))
		r := 4 * fS
		col := ink
		if name == nxt && nxtT < 24 {
			col = rgb{255, 196, 92}
		}
		if name == "Sunrise" {
			c.ellipseRing(x-r, y-r, x+r, y+r, fS, col)
		} else {
			c.ellipse(x-r, y-r, x+r, y+r, col)
		}
	}

	// now marker
	nx, ny := X(hour), Y(alt)
	if alt > -0.833 {
		m := c.ellipseMask(nx, ny, 26*fS, 26*fS, 140)
		gaussBlur(m, c.w, c.h, 10*fS)
		c.maskOver(m, rgb{255, 226, 150})
		c.ellipse(nx-9*fS, ny-9*fS, nx+9*fS, ny+9*fS, rgb{255, 214, 110})
	} else {
		c.ellipseRing(nx-6*fS, ny-6*fS, nx+6*fS, ny+6*fS, 2*fS, ink)
	}
	c.stroke([]pt{{nx, byH + 6*fS}, {nx, byH + 14*fS}}, 2*fS, ink)

	// ---- five prayers row ----
	rowY := float64(398 * S)
	cell := (bx1 - bx0) / 5
	for i, p := range order {
		cx := bx0 + cell*float64(i) + cell/2
		active := p == nxt
		if active {
			c.roundRect(cx-cell/2+6*fS, rowY-6*fS, cx+cell/2-6*fS, rowY+64*fS, 14*fS, lerp(top, rgb{255, 196, 92}, 0.85))
		}
		if p == cur && !active {
			c.roundRectRing(cx-cell/2+6*fS, rowY-6*fS, cx+cell/2-6*fS, rowY+64*fS, 14*fS, 2*fS, rowSoft)
		}
		col, col2 := rowInk, rowSoft
		if active {
			col, col2 = rgb{20, 22, 30}, rgb{60, 50, 30}
		}
		tf, nf := f.face(26, true), f.face(15, true)
		up := strings.ToUpper(p)
		c.text(nf, cx-textLength(nf, up)/2, rowY+2*fS, up, col2)
		tt := fmtHour(pr[p])
		c.text(tf, cx-textLength(tf, tt)/2, rowY+22*fS, tt, col)
	}

	return &canvasResult{resizeLanczos(c.img, W, H)}
}
