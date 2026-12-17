package main

import "math"

const hueStep = 15.0

func wrapHue(h float64) float64 {
	if math.IsNaN(h) || math.IsInf(h, 0) {
		return 0
	}
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	return h
}

// HSV hue rotation: preserve value and saturation, including black and white.
func rotateHue(c RGB, degrees float64) RGB {
	h := wrapHue(degrees)
	if h == 0 {
		return c
	}
	r, g, b := float64(c.R), float64(c.G), float64(c.B)
	mx, mn := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	d := mx - mn
	if d == 0 {
		return c
	}
	var orig float64
	switch mx {
	case r:
		orig = 60 * (g - b) / d
	case g:
		orig = 60 * ((b-r)/d + 2)
	default:
		orig = 60 * ((r-g)/d + 4)
	}
	hp := wrapHue(orig+h) / 60
	x := d * (1 - math.Abs(math.Mod(hp, 2)-1))
	var a, f, z float64
	switch int(hp) {
	case 0:
		a, f = d, x
	case 1:
		a, f = x, d
	case 2:
		f, z = d, x
	case 3:
		f, z = x, d
	case 4:
		a, z = x, d
	default:
		a, z = d, x
	}
	return RGB{uint8(math.Round(a + mn)), uint8(math.Round(f + mn)), uint8(math.Round(z + mn))}
}

func tintFrame(f [144]RGB, h float64) [144]RGB {
	if wrapHue(h) == 0 {
		return f
	}
	for i, c := range f {
		f[i] = rotateHue(c, h)
	}
	return f
}

type hueMotion struct{ from, to, start float64 }

func (m *hueMotion) at(t float64) float64 { return m.from + (m.to-m.from)*smooth((t-m.start)/.22) }
func (m *hueMotion) shift(t float64, d int) {
	cur := m.at(t)
	m.from = cur
	m.to += float64(d) * hueStep
	m.start = t
}

func (m *hueMotion) choose(t, h float64) {
	cur := m.at(t)
	delta := wrapHue(h-cur+180) - 180
	m.from = cur
	m.to = cur + delta
	m.start = t
}

// Some firmware sends an absolute brightness report instead of relative detents.
// Do not infer a direction from the first absolute report. Ignore other controls.
type dialDecoder struct {
	last         int
	seen         bool
	relativeSeen bool
}

func isDialReport(b []byte) bool {
	return len(b) >= 5 && b[0] == 3 && b[1] == 0 && ((b[2] == 0xcc && b[4] == 1) || (b[2] == 0x0c && b[4] == 0))
}

func (d *dialDecoder) event(b []byte) int {
	if !isDialReport(b) {
		return 0
	}
	if v := dialDelta(b); v != 0 {
		d.relativeSeen = true
		return v
	}
	if b[2] != 0x0c {
		return 0
	}
	old, seen := d.last, d.seen
	d.last, d.seen = int(b[3]), true
	if !seen || d.relativeSeen {
		return 0
	}
	if d.last > old {
		return 1
	}
	if d.last < old {
		return -1
	}
	return 0
}
