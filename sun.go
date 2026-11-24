package main

// Sun, moon, prayer-time and Hijri math. A line-for-line port of the
// Python skyclock (praytimes.org formulation, Meeus ch. 48 moon phase).

import (
	"math"
	"time"
)

const (
	lat, lng         = 33.84, -117.91 // home, to ~1 km (Anaheim): the sky and sun curve
	isocLat, isocLng = 33.7555012, -117.9584296
)

var adjustMin = map[string]float64{"Dhuhr": 1, "Maghrib": 3} // ISOC azanParams.adjustments

var tz *time.Location

func init() {
	var err error
	if tz, err = time.LoadLocation("America/Los_Angeles"); err != nil {
		panic(err)
	}
}

func rad(d float64) float64 { return d * math.Pi / 180 }
func deg(r float64) float64 { return r * 180 / math.Pi }

// fmod is Python's float %: the result takes the divisor's sign.
func fmod(x, m float64) float64 { return x - m*math.Floor(x/m) }

// ordinal is Python's date.toordinal() for the calendar date of t.
func ordinal(t time.Time) int {
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	return int(d.Unix()/86400) + 719163
}

func sun(jd float64) (decl, eqt float64) {
	d := jd - 2451545.0
	g := rad(fmod(357.529+0.98560028*d, 360))
	q := fmod(280.459+0.98564736*d, 360)
	L := rad(fmod(q+1.915*math.Sin(g)+0.020*math.Sin(2*g), 360))
	e := rad(23.439 - 0.00000036*d)
	ra := deg(math.Atan2(math.Cos(e)*math.Sin(L), math.Cos(L))) / 15
	decl = math.Asin(math.Sin(e) * math.Sin(L))
	eqt = q/15 - fmod(ra, 24)
	eqt = fmod(eqt+12, 24) - 12
	return
}

func jdOf(t time.Time) float64 { return float64(ordinal(t)) + 1721424.5 }

func utcOffsetHours(t time.Time) float64 {
	_, off := time.Date(t.Year(), t.Month(), t.Day(), 12, 0, 0, 0, tz).Zone()
	return float64(off) / 3600
}

var prayerOrder = []string{"Fajr", "Sunrise", "Dhuhr", "Asr", "Maghrib", "Isha"}

// prayerMinutesExact: unrounded local minutes after midnight, ISOC adjustments applied.
func prayerMinutesExact(d time.Time) map[string]float64 {
	jd := jdOf(d) - isocLng/360
	off := utcOffsetHours(d)
	la := rad(isocLat)

	noon := func(t float64) float64 {
		_, eqt := sun(jd + t/24)
		return 12 - eqt
	}
	atAngle := func(angle, t float64, ccw bool) float64 {
		decl, _ := sun(jd + t/24)
		a := rad(angle)
		x := (-math.Sin(a) - math.Sin(la)*math.Sin(decl)) / (math.Cos(la) * math.Cos(decl))
		h := deg(math.Acos(math.Max(-1, math.Min(1, x)))) / 15
		if ccw {
			return noon(t) - h
		}
		return noon(t) + h
	}
	asr := func(t float64) float64 {
		decl, _ := sun(jdOf(d) - 0.5)
		ang := -deg(math.Atan(1 / (1 + math.Tan(math.Abs(la-decl)))))
		return atAngle(ang, t, false)
	}
	t := map[string]float64{"Fajr": 5, "Sunrise": 6, "Dhuhr": 12, "Asr": 13, "Maghrib": 18, "Isha": 18}
	for i := 0; i < 2; i++ { // two passes, as praytimes does
		t = map[string]float64{
			"Fajr":    atAngle(15, t["Fajr"], true),
			"Sunrise": atAngle(0.833, t["Sunrise"], true),
			"Dhuhr":   noon(t["Dhuhr"]),
			"Asr":     asr(t["Asr"]),
			"Maghrib": atAngle(0.833, t["Maghrib"], false),
			"Isha":    atAngle(15, t["Isha"], false),
		}
	}
	shift := off - isocLng/15
	out := map[string]float64{}
	for k, v := range t {
		out[k] = (v+shift)*60 + adjustMin[k]
	}
	return out
}

// prayerTimes: local clock hours for each prayer on date d, on whole minutes.
// ISOC drops the seconds (floor); Maghrib rounds up so it is never shown early.
func prayerTimes(d time.Time) map[string]float64 {
	out := map[string]float64{}
	for k, mins := range prayerMinutesExact(d) {
		if k == "Maghrib" {
			out[k] = math.Ceil(mins-1e-9) / 60
		} else {
			out[k] = math.Floor(mins) / 60
		}
	}
	return out
}

// sunAltitude in degrees at t. Like the Python it ignores seconds in the Julian day.
func sunAltitude(t time.Time) float64 {
	u := t.UTC()
	jd := float64(ordinal(u)) + 1721424.5 + (float64(u.Hour())+float64(u.Minute())/60)/24
	decl, eqt := sun(jd)
	solar := float64(u.Hour()) + float64(u.Minute())/60 + float64(u.Second())/3600 + lng/15 + eqt
	ha := rad((solar - 12) * 15)
	l := rad(lat)
	return deg(math.Asin(math.Sin(l)*math.Sin(decl) + math.Cos(l)*math.Cos(decl)*math.Cos(ha)))
}

// moonPhase returns the lit fraction 0..1 and whether the moon is waxing.
func moonPhase(t time.Time) (float64, bool) {
	u := t.UTC()
	jd := float64(ordinal(u)) + 1721424.5 + (float64(u.Hour())+float64(u.Minute())/60+float64(u.Second())/3600)/24
	T := (jd - 2451545.0) / 36525
	D := rad(fmod(297.8501921+445267.1114034*T-0.0018819*T*T, 360))
	Ms := rad(fmod(357.5291092+35999.0502909*T-0.0001536*T*T, 360))
	Mm := rad(fmod(134.9633964+477198.8675055*T+0.0087414*T*T, 360))
	i := 180 - deg(D) - 6.289*math.Sin(Mm) + 2.100*math.Sin(Ms) - 1.274*math.Sin(2*D-Mm) -
		0.658*math.Sin(2*D) - 0.214*math.Sin(2*Mm) - 0.110*math.Sin(D)
	frac := (1 + math.Cos(rad(i))) / 2
	return frac, fmod(deg(D), 360) < 180
}

var hijriMonths = []string{"Muharram", "Safar", "Rabi' al-Awwal", "Rabi' al-Thani", "Jumada al-Ula",
	"Jumada al-Akhirah", "Rajab", "Sha'ban", "Ramadan", "Shawwal", "Dhu al-Qa'dah", "Dhu al-Hijjah"}

// hijri is Umm al-Qura (what ISOC shows), from the hijridate month table.
func hijri(d time.Time) string {
	rjd := ordinal(d) + 1721425 - 2400000
	if rjd < monthStarts[0] || rjd >= monthStarts[len(monthStarts)-1] {
		return hijriTabular(d)
	}
	lo, hi := 0, len(monthStarts)-1 // last index with monthStarts[i] <= rjd
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if monthStarts[mid] <= rjd {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return itoa(rjd-monthStarts[lo]+1) + " " + hijriMonths[lo%12] + " " + itoa(1343+lo/12)
}

// hijriTabular is the fallback outside the table, as in the Python.
func hijriTabular(d time.Time) string {
	jd := int(jdOf(d) + 0.5)
	l := jd - 1948440 + 10632
	n := (l - 1) / 10631
	l = l - 10631*n + 354
	j := ((10985-l)/5316)*((50*l)/17719) + (l/5670)*((43*l)/15238)
	l = l - ((30-j)/15)*((17719*j)/50) - (j/16)*((15238*j)/43) + 29
	m := (24 * l) / 709
	day := l - (709*m)/24
	year := 30*n + j - 30
	return itoa(day) + " " + hijriMonths[m-1] + " " + itoa(year)
}
