package main

import (
	"image"
	"image/color"
	"math"

	"golang.org/x/image/vector"
)

type rgb [3]int

func (c rgb) nrgba(a uint8) color.NRGBA { return color.NRGBA{uint8(c[0]), uint8(c[1]), uint8(c[2]), a} }

type pt struct{ x, y float64 }

// canvas wraps the supersampled RGBA image with anti-aliased shape fills.
type canvas struct {
	img  *image.RGBA
	w, h int
}

func newCanvas(w, h int) *canvas {
	return &canvas{img: image.NewRGBA(image.Rect(0, 0, w, h)), w: w, h: h}
}

func (c *canvas) hline(y int, col rgb) {
	px := [4]uint8{uint8(col[0]), uint8(col[1]), uint8(col[2]), 255}
	row := c.img.Pix[y*c.img.Stride : y*c.img.Stride+c.w*4]
	for x := 0; x < c.w; x++ {
		copy(row[x*4:], px[:])
	}
}

func signedArea(p []pt) float64 {
	a := 0.0
	for i := range p {
		j := (i + 1) % len(p)
		a += p[i].x*p[j].y - p[j].x*p[i].y
	}
	return a / 2
}

// orient returns p wound in the given direction (sign of signedArea).
func orient(p []pt, sign float64) []pt {
	if signedArea(p)*sign >= 0 {
		return p
	}
	q := make([]pt, len(p))
	for i := range p {
		q[len(p)-1-i] = p[i]
	}
	return q
}

// fillPolys fills the union (nonzero, same winding) of polygons with col at alpha a.
func (c *canvas) fillPolys(polys [][]pt, col rgb, a uint8) {
	minx, miny, maxx, maxy := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range polys {
		for _, q := range p {
			minx, maxx = math.Min(minx, q.x), math.Max(maxx, q.x)
			miny, maxy = math.Min(miny, q.y), math.Max(maxy, q.y)
		}
	}
	if math.IsInf(minx, 1) {
		return
	}
	r := image.Rect(int(math.Floor(minx))-1, int(math.Floor(miny))-1, int(math.Ceil(maxx))+1, int(math.Ceil(maxy))+1).Intersect(c.img.Bounds())
	if r.Empty() {
		return
	}
	z := vector.NewRasterizer(r.Dx(), r.Dy())
	for _, p := range polys {
		if len(p) < 3 {
			continue
		}
		z.MoveTo(float32(p[0].x-float64(r.Min.X)), float32(p[0].y-float64(r.Min.Y)))
		for _, q := range p[1:] {
			z.LineTo(float32(q.x-float64(r.Min.X)), float32(q.y-float64(r.Min.Y)))
		}
		z.ClosePath()
	}
	z.Draw(c.img, r, image.NewUniform(col.nrgba(a)), image.Point{})
}

func ellipsePts(cx, cy, rx, ry float64) []pt {
	n := int(math.Max(24, math.Min(180, (rx+ry)*0.9)))
	p := make([]pt, n)
	for i := range p {
		a := 2 * math.Pi * float64(i) / float64(n)
		p[i] = pt{cx + rx*math.Cos(a), cy + ry*math.Sin(a)}
	}
	return p
}

func (c *canvas) ellipse(x0, y0, x1, y1 float64, col rgb) {
	c.fillPolys([][]pt{orient(ellipsePts((x0+x1)/2, (y0+y1)/2, (x1-x0)/2, (y1-y0)/2), 1)}, col, 255)
}

// ellipseRing draws an outline of the given width, inside the box (as PIL does).
func (c *canvas) ellipseRing(x0, y0, x1, y1, width float64, col rgb) {
	cx, cy, rx, ry := (x0+x1)/2, (y0+y1)/2, (x1-x0)/2, (y1-y0)/2
	c.fillPolys([][]pt{orient(ellipsePts(cx, cy, rx, ry), 1), orient(ellipsePts(cx, cy, rx-width, ry-width), -1)}, col, 255)
}

func roundRectPts(x0, y0, x1, y1, r float64) []pt {
	r = math.Min(r, math.Min((x1-x0)/2, (y1-y0)/2))
	const seg = 12
	var p []pt
	corner := func(cx, cy, a0 float64) {
		for i := 0; i <= seg; i++ {
			a := a0 + (math.Pi/2)*float64(i)/seg
			p = append(p, pt{cx + r*math.Cos(a), cy + r*math.Sin(a)})
		}
	}
	corner(x1-r, y1-r, 0)
	corner(x0+r, y1-r, math.Pi/2)
	corner(x0+r, y0+r, math.Pi)
	corner(x1-r, y0+r, 3*math.Pi/2)
	return p
}

func (c *canvas) roundRect(x0, y0, x1, y1, r float64, col rgb) {
	c.fillPolys([][]pt{orient(roundRectPts(x0, y0, x1, y1, r), 1)}, col, 255)
}

func (c *canvas) roundRectRing(x0, y0, x1, y1, r, width float64, col rgb) {
	c.fillPolys([][]pt{
		orient(roundRectPts(x0, y0, x1, y1, r), 1),
		orient(roundRectPts(x0+width, y0+width, x1-width, y1-width, r-width), -1),
	}, col, 255)
}

// polygon fills a closed shape at alpha a (0..255).
func (c *canvas) polygon(p []pt, col rgb, a uint8) {
	c.fillPolys([][]pt{orient(p, 1)}, col, a)
}

// stroke draws a polyline of the given width with round joins.
func (c *canvas) stroke(p []pt, width float64, col rgb) {
	hw := width / 2
	var polys [][]pt
	for i := 0; i+1 < len(p); i++ {
		dx, dy := p[i+1].x-p[i].x, p[i+1].y-p[i].y
		l := math.Hypot(dx, dy)
		if l == 0 {
			continue
		}
		nx, ny := -dy/l*hw, dx/l*hw
		polys = append(polys, orient([]pt{
			{p[i].x + nx, p[i].y + ny}, {p[i+1].x + nx, p[i+1].y + ny},
			{p[i+1].x - nx, p[i+1].y - ny}, {p[i].x - nx, p[i].y - ny},
		}, 1))
	}
	if len(p) > 2 {
		for _, q := range p[1 : len(p)-1] {
			polys = append(polys, orient(ellipsePts(q.x, q.y, hw, hw), 1))
		}
	}
	c.fillPolys(polys, col, 255)
}

// maskOver blends col over the image where mask is set (mask 0..255 per pixel).
func (c *canvas) maskOver(mask []float32, col rgb) {
	for i := 0; i < c.w*c.h; i++ {
		m := mask[i] / 255
		if m <= 0 {
			continue
		}
		o := i * 4
		for k := 0; k < 3; k++ {
			v := float32(c.img.Pix[o+k])
			c.img.Pix[o+k] = uint8(v + (float32(col[k])-v)*m + 0.5)
		}
	}
}

func (c *canvas) ellipseMask(cx, cy, rx, ry float64, fill float32) []float32 {
	m := make([]float32, c.w*c.h)
	for y := int(math.Max(0, cy-ry)); y <= int(math.Min(float64(c.h-1), cy+ry)); y++ {
		dy := (float64(y) + 0.5 - cy) / ry
		if math.Abs(dy) > 1 {
			continue
		}
		hw := rx * math.Sqrt(1-dy*dy)
		for x := int(math.Max(0, cx-hw)); x <= int(math.Min(float64(c.w-1), cx+hw)); x++ {
			m[y*c.w+x] = fill
		}
	}
	return m
}

// boxBlurLine is a running-sum box blur of radius r over one line.
func boxBlurLine(src, dst []float32, r int) {
	n := len(src)
	win := float32(2*r + 1)
	var sum float32
	for i := -r; i <= r; i++ {
		sum += src[clampi(i, 0, n-1)]
	}
	for i := 0; i < n; i++ {
		dst[i] = sum / win
		sum += src[clampi(i+r+1, 0, n-1)] - src[clampi(i-r, 0, n-1)]
	}
}

func clampi(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// gaussBlur approximates a Gaussian of the given sigma with three box blurs.
func gaussBlur(m []float32, w, h int, sigma float64) {
	// box sizes for three passes (Kovesi / Ivan Kutskir)
	wi := math.Sqrt(12*sigma*sigma/3 + 1)
	wl := int(math.Floor(wi))
	if wl%2 == 0 {
		wl--
	}
	wu := wl + 2
	mi := (12*sigma*sigma - 3*float64(wl*wl) - 12*float64(wl)*3 - 9) / (-4*float64(wl) - 4)
	mr := int(math.Round(mi))
	tmp := make([]float32, max(w, h))
	out := make([]float32, max(w, h))
	for pass := 0; pass < 3; pass++ {
		size := wl
		if pass >= mr {
			size = wu
		}
		r := (size - 1) / 2
		for y := 0; y < h; y++ {
			row := m[y*w : (y+1)*w]
			boxBlurLine(row, out[:w], r)
			copy(row, out[:w])
		}
		for x := 0; x < w; x++ {
			for y := 0; y < h; y++ {
				tmp[y] = m[y*w+x]
			}
			boxBlurLine(tmp[:h], out[:h], r)
			for y := 0; y < h; y++ {
				m[y*w+x] = out[y]
			}
		}
	}
}

func lanczos(x float64) float64 {
	if x == 0 {
		return 1
	}
	if math.Abs(x) >= 3 {
		return 0
	}
	px := math.Pi * x
	return 3 * math.Sin(px) * math.Sin(px/3) / (px * px)
}

// resizeLanczos shrinks src by an integer-ish factor with a Lanczos3 filter (as PIL does).
func resizeLanczos(src *image.RGBA, w, h int) *image.RGBA {
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	type tap struct {
		lo int
		w  []float64
	}
	weights := func(in, out int) []tap {
		scale := float64(in) / float64(out)
		support := 3 * scale
		taps := make([]tap, out)
		for i := range taps {
			center := (float64(i) + 0.5) * scale
			lo := int(math.Max(0, math.Floor(center-support+0.5)))
			hi := int(math.Min(float64(in), math.Floor(center+support+0.5)))
			ws := make([]float64, hi-lo)
			sum := 0.0
			for j := range ws {
				ws[j] = lanczos((float64(lo+j) + 0.5 - center) / scale)
				sum += ws[j]
			}
			for j := range ws {
				ws[j] /= sum
			}
			taps[i] = tap{lo, ws}
		}
		return taps
	}
	tx, ty := weights(sw, w), weights(sh, h)
	mid := make([]float64, sh*w*3)
	for y := 0; y < sh; y++ {
		for x := 0; x < w; x++ {
			var r, g, b float64
			for j, wt := range tx[x].w {
				o := y*src.Stride + (tx[x].lo+j)*4
				r += wt * float64(src.Pix[o])
				g += wt * float64(src.Pix[o+1])
				b += wt * float64(src.Pix[o+2])
			}
			o := (y*w + x) * 3
			mid[o], mid[o+1], mid[o+2] = r, g, b
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	clamp := func(v float64) uint8 {
		return uint8(math.Max(0, math.Min(255, math.Round(v))))
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var r, g, b float64
			for j, wt := range ty[y].w {
				o := ((ty[y].lo+j)*w + x) * 3
				r += wt * mid[o]
				g += wt * mid[o+1]
				b += wt * mid[o+2]
			}
			dst.SetRGBA(x, y, color.RGBA{clamp(r), clamp(g), clamp(b), 255})
		}
	}
	return dst
}
