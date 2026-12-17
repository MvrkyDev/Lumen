package main

import (
	"math"
	"time"
)

type RGB struct{ R, G, B uint8 }
type Key struct {
	Name       string
	X, Y, W, H float64
	Scan       int
	LED        int
	Sun        bool
}

// ISO LED map from Eruption. See THIRD_PARTY_NOTICES.md.
// Copyright (c) 2019-2022, The Eruption Development Team (GPL-3.0-or-later).
var keys []Key
var ledMap = []int{
	255, 0, 6, 12, 18, 24, 29, 33, 49, 54, 60, 66, 72, 79, 87, 2,
	7, 13, 19, 25, 30, 34, 50, 55, 61, 67, 73, 80, 88, 5, 8, 14,
	20, 26, 31, 35, 51, 56, 62, 68, 74, 1, 4, 96, 15, 21, 27, 32,
	36, 52, 57, 63, 69, 75, 82, 124, 16, 37, 3, 11, 17, 23, 28, 48,
	53, 59, 65, 78, 84, 113, 103, 114, 120, 125, 129, 115, 121, 126, 130, 116,
	122, 127, 117, 128, 255, 255, 9, 85, 86, 255, 255, 255, 255, 255, 255, 255,
	131, 89, 119, 99, 70, 255, 104, 106, 109, 102, 111, 105, 107, 110, 100, 101,
	255, 255, 255, 255, 255, 255, 255, 108, 255, 255, 255, 255, 255, 10, 255, 83,
}

func add(n string, x, y, w, h float64, ev, scan int, sun bool) {
	if ev == 0x1c0 {
		keys = append(keys, Key{n, x, y, w, h, scan, 76, sun})
		return
	}
	if ev >= 0 && ev < len(ledMap) && ledMap[ev] != 255 {
		keys = append(keys, Key{n, x, y, w, h, scan, ledMap[ev], sun})
	}
}

func row(y, x float64, names []string, widths []float64, codes []int) {
	for i, n := range names {
		w := 1.
		if widths != nil {
			w = widths[i]
		}
		add(n, x, y, w, 1, codes[i], codes[i], false)
		x += w
	}
}

func init() {
	add("Esc", 0, 0, 1, 1, 1, 1, false)
	for i := 0; i < 12; i++ {
		ev := 59 + i
		if i >= 10 {
			ev = 87 + i - 10
		}
		add("F"+itoa(i+1), 2+float64(i)+.5*float64(i/4), 0, 1, 1, ev, ev, false)
	}
	add("Prt", 15.4, 0, 1, 1, 99, 0x137, false)
	add("Scr", 16.4, 0, 1, 1, 70, 70, false)
	add("Pause", 17.4, 0, 1, 1, 119, 0x245, false)
	row(1.5, 0, []string{"`", "1", "2", "3", "4", "5", "6", "7", "8", "9", "0", "-", "=", "Back"}, []float64{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 2}, []int{41, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14})
	row(2.5, 0, []string{"Tab", "Q", "W", "E", "R", "T", "Y", "U", "I", "O", "P", "[", "]"}, []float64{1.5, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, []int{15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27})
	add("Enter", 13.5, 2.5, 1.5, 2, 28, 28, false)
	row(3.5, 0, []string{"Caps", "A", "S", "D", "F", "G", "H", "J", "K", "L", ";", "'", "#"}, []float64{1.75, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, .75}, []int{58, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 43})
	row(4.5, 0, []string{"Shift", "\\", "Z", "X", "C", "V", "B", "N", "M", ",", ".", "/", "Shift"}, []float64{1.25, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 2.75}, []int{42, 86, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54})
	add("Ctrl", 0, 5.5, 1.25, 1, 29, 29, false)
	add("Win", 1.25, 5.5, 1.25, 1, 125, 0x15b, false)
	add("Alt", 2.5, 5.5, 1.25, 1, 56, 56, false)
	add("Space", 3.75, 5.5, 6.25, 1, 57, 57, false)
	add("AltGr", 10, 5.5, 1.25, 1, 100, 0x138, false)
	add("Fn", 11.25, 5.5, 1.25, 1, 127, 0, false)
	add("Menu", 12.5, 5.5, 1.25, 1, 0x1c0, 0x15d, false)
	add("Ctrl", 13.75, 5.5, 1.25, 1, 97, 0x11d, false)
	for i, v := range []struct {
		n      string
		ev, sc int
	}{{"Ins", 110, 0x152}, {"Home", 102, 0x147}, {"PgUp", 104, 0x149}, {"Del", 111, 0x153}, {"End", 107, 0x14f}, {"PgDn", 109, 0x151}} {
		add(v.n, 15.4+float64(i%3), 1.5+float64(i/3), 1, 1, v.ev, v.sc, false)
	}
	add("Up", 16.4, 4.5, 1, 1, 103, 0x148, false)
	add("Left", 15.4, 5.5, 1, 1, 105, 0x14b, false)
	add("Down", 16.4, 5.5, 1, 1, 108, 0x150, false)
	add("Right", 17.4, 5.5, 1, 1, 106, 0x14d, false)
	for i, v := range []struct {
		n      string
		ev, sc int
	}{{"Num", 69, 69}, {"/", 98, 0x135}, {"*", 55, 55}, {"-", 74, 74}} {
		add(v.n, 18.8+float64(i), 1.5, 1, 1, v.ev, v.sc, false)
	}
	for i, ev := range []int{71, 72, 73, 75, 76, 77, 79, 80, 81} {
		add(itoa(7-i/3*3+i%3), 18.8+float64(i%3), 2.5+float64(i/3), 1, 1, ev, ev, true)
	}
	add("+", 21.8, 2.5, 1, 2, 78, 78, false)
	add("Enter", 21.8, 4.5, 1, 2, 96, 0x11c, false)
	add("0", 18.8, 5.5, 2, 1, 82, 82, false)
	add(".", 20.8, 5.5, 1, 1, 83, 83, false)

}

func itoa(n int) string {
	if n >= 10 {
		return string(rune('0'+n/10)) + string(rune('0'+n%10))
	}
	return string(rune('0' + n))
}

func clamp(x float64) float64 { return math.Max(0, math.Min(1, x)) }
func blend(a, b RGB, t float64) RGB {
	t = clamp(t)
	return RGB{uint8(float64(a.R)*(1-t) + float64(b.R)*t + .5), uint8(float64(a.G)*(1-t) + float64(b.G)*t + .5), uint8(float64(a.B)*(1-t) + float64(b.B)*t + .5)}
}

func scale(c RGB, t float64) RGB { return blend(RGB{}, c, t) }
func gauss(x, s float64) float64 { return math.Exp(-.5 * x * x / (s * s)) }

type Settings struct {
	Brightness, Interval, Travel, Width, Reaction float64
	Solar, Reactive                               bool
	Speed                                         float64
	Hue                                           float64
	Purple, Blue, Gold                            RGB
}

func defaults() Settings {
	return Settings{1, 8.5, 6.4, 1, 1.15, true, true, 1, 0, RGB{48, 48, 255}, RGB{153, 53, 255}, RGB{255, 69, 244}}
}

type Ripple struct{ X, Y, T float64 }

func smooth(x float64) float64 { x = clamp(x); return x * x * (3 - 2*x) }
func luminance(c RGB) float64 {
	linear := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= .04045 {
			return x / 12.92
		}
		return math.Pow((x+.055)/1.055, 2.4)
	}
	return .2126*linear(c.R) + .7152*linear(c.G) + .0722*linear(c.B)
}

// Brightness-aware photographic negative. Dark colours get white; bright colours
// get an RGB complement, darkened if needed for legibility. No second hue rotation.
func contrastColor(c RGB) RGB {
	l := luminance(c)
	if l <= .24 {
		return RGB{255, 255, 255}
	}
	n := RGB{255 - c.R, 255 - c.G, 255 - c.B}
	mx := math.Max(float64(n.R), math.Max(float64(n.G), float64(n.B)))
	if mx > 0 {
		n = RGB{uint8(math.Round(float64(n.R) * 230 / mx)), uint8(math.Round(float64(n.G) * 230 / mx)), uint8(math.Round(float64(n.B) * 230 / mx))}
	}
	for i := 0; i < 16 && (l+.05)/(luminance(n)+.05) < 3; i++ {
		n = scale(n, .85)
	}
	return n
}

func cornerDistance(k Key) float64 {
	return math.Hypot(22.3-(k.X+k.W/2), 1.4*(6.0-(k.Y+k.H/2)))
}

func frame(t float64, s Settings, r []Ripple) [144]RGB { return frameAt(t, t, s, r) }
func frameAt(t, reactionTime float64, s Settings, r []Ripple) [144]RGB {
	var out [144]RGB
	a, b, c := rotateHue(s.Purple, s.Hue), rotateHue(s.Blue, s.Hue), rotateHue(s.Gold, s.Hue)
	period := math.Max(.1, s.Interval)
	travel := math.Min(period, math.Max(.1, s.Travel))
	p := math.Mod(t, period)
	if p < 0 {
		p += period
	}
	width := math.Max(.3, math.Min(1.5, s.Width))
	// Radial distances are fixed to the physical numpad bottom-right corner.
	// Extend beyond the furthest key to let the entire trailing wave fade away.
	radius := -1.2 + (24+8*width)*p/travel
	env := smooth(p/.3) * smooth((travel-p)/.5)
	if p >= travel || !s.Solar {
		env = 0
	}
	for _, k := range keys {
		d := cornerDistance(k)
		bgMix := .12 + .15*(.5+.5*math.Sin(d*.32-t*.29))
		col := blend(scale(a, .59), scale(b, .48), bgMix)
		if env > 0 {
			// Pink leading crest, violet body and blue trailing wash.
			delta := d - radius
			wash := gauss(delta+3.6*width, 1.65*width) * env
			body := gauss(delta+1.75*width, 1.15*width) * env
			crest := gauss(delta, .70*width) * env
			col = blend(col, a, .86*wash)
			col = blend(col, b, .98*body)
			col = blend(col, c, crest)
		}
		if s.Reactive && s.Reaction > 0 {
			strongest := 0.0
			x, y := k.X+k.W/2, k.Y+k.H/2
			for _, q := range r {
				age := reactionTime - q.T
				if age < 0 || age >= s.Reaction {
					continue
				}
				f := age / s.Reaction
				dist := math.Hypot(x-q.X, y-q.Y)
				if dist > 3.4 {
					continue
				}
				flash := gauss(dist, .32) * math.Exp(-age*7) * (1 - f)
				ring := gauss(dist-2.8*f, .34+.1*f) * math.Pow(1-f, 1.65) * smooth((3.4-dist)/.6)
				strongest = math.Max(strongest, math.Max(flash, ring))
			}
			if strongest > .001 {
				col = blend(col, contrastColor(col), strongest)
			}
		}
		out[k.LED] = scale(col, s.Brightness)
	}
	return out
}

func packets(c [144]RGB) [7][65]byte {
	var raw [448]byte
	raw[0] = 0xa1
	raw[1] = 1
	raw[2] = 1
	raw[3] = 0xb4
	for i, v := range c {
		o := 4 + (i/12)*36 + i%12
		raw[o] = v.R
		raw[o+12] = v.G
		raw[o+24] = v.B
	}
	var p [7][65]byte
	for i := range p {
		copy(p[i][1:], raw[i*64:(i+1)*64])
	}
	return p
}

var started = time.Now()

func elapsed() float64 { return time.Since(started).Seconds() }
