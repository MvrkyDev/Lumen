package main

import (
	"math"

	"testing"
)

func TestLayout(t *testing.T) {
	seen := map[int]string{}
	ns := 0
	for _, k := range keys {
		if prev, ok := seen[k.LED]; ok {
			t.Errorf("duplicate LED %d (%s and %s)", k.LED, prev, k.Name)
		}
		seen[k.LED] = k.Name
		if k.LED < 0 || k.LED >= 144 {
			t.Fatal(k)
		}
		if k.Sun {
			ns++
			if k.X < 18.8 || k.X >= 21.8 || k.Y < 2.5 || k.Y >= 5.5 {
				t.Fatal(k)
			}
		}
	}
	if ns != 9 {
		t.Fatal(ns)
	}
	if len(keys) != 105 {
		t.Errorf("expected 105 ISO keys, found %d", len(keys))
	}
}

func TestPacket(t *testing.T) {
	var c [144]RGB
	for i := range c {
		c[i] = RGB{uint8(i), uint8(255 - i), uint8(i ^ 0x55)}
	}
	p := packets(c)
	var b []byte
	for _, x := range p {
		if x[0] != 0 {
			t.Fatal("report ID")
		}
		b = append(b, x[1:]...)
	}
	if len(b) != 448 || b[0] != 0xa1 || b[1] != 1 || b[2] != 1 || b[3] != 0xb4 {
		t.Fatal("header")
	}
	for i, x := range c {
		o := 4 + (i/12)*36 + i%12
		if b[o] != x.R || b[o+12] != x.G || b[o+24] != x.B {
			t.Fatal(i)
		}
	}
}

func TestEffect(t *testing.T) {
	s := defaults()
	changed := 0
	maxChange := 0.0
	for i := 0; i < 3000; i++ {
		f, g := frame(float64(i)/25, s, nil), frame(float64(i+1)/25, s, nil)
		for _, k := range keys {
			a, b := f[k.LED], g[k.LED]
			if a != b {
				changed++
			}
			for _, d := range []float64{float64(a.R) - float64(b.R), float64(a.G) - float64(b.G), float64(a.B) - float64(b.B)} {
				maxChange = math.Max(maxChange, math.Abs(d))
			}
		}
	}
	if changed < 10000 || maxChange > 55 {
		t.Fatal(changed, maxChange)
	}
	// Every phase joins seamlessly, and disabled animation never emits a crest.
	for _, v := range []float64{0, 8.5, 17} {
		a, b := frame(v-1e-7, s, nil), frame(v, s, nil)
		if a != b {
			t.Fatal("cycle seam", v)
		}
	}
	// Measure timing of maximum wave contribution near and far from origin.
	near, far := keys[0], keys[0]
	for _, k := range keys {
		if cornerDistance(k) < cornerDistance(near) {
			near = k
		}
		if cornerDistance(k) > cornerDistance(far) {
			far = k
		}
	}
	peak := func(k Key) float64 {
		best, when := -1., 0.
		for i := 0; i < 320; i++ {
			tt := float64(i) / 50
			f := frame(tt, s, nil)
			score := float64(f[k.LED].R)
			if score > best {
				best, when = score, tt
			}
		}
		return when
	}
	if peak(near) >= peak(far) {
		t.Fatal("wrong propagation", peak(near), peak(far))
	}
	t.Logf("3000 frames, max channel step %.0f; near peak %.2fs, far peak %.2fs", maxChange, peak(near), peak(far))
}

func TestContrast(t *testing.T) {
	if contrastColor(RGB{255, 0, 0}) != (RGB{255, 255, 255}) {
		t.Fatal("red must flash white")
	}
	sky := RGB{120, 205, 255}
	n := contrastColor(sky)
	if !(n.R > n.G && n.R > n.B) {
		t.Fatal("sky must flash red", n)
	}
	for i := 0; i < 24; i++ {
		for _, c := range []RGB{{48, 48, 255}, {153, 53, 255}, {255, 69, 244}, {120, 205, 255}, {255, 225, 50}} {
			v := rotateHue(c, float64(i)*15)
			n := contrastColor(v)
			a, b := luminance(v), luminance(n)
			ratio := (math.Max(a, b) + .05) / (math.Min(a, b) + .05)
			if ratio < 3 {
				t.Fatal(i, v, n, ratio)
			}
		}
	}
	s := defaults()
	s.Solar = false
	k := keys[10]
	r := []Ripple{{k.X + k.W/2, k.Y + k.H/2, 5}}
	a := frame(5, s, nil)
	b := frame(5, s, r)
	if b[k.LED] != contrastColor(a[k.LED]) {
		t.Fatal("wrong flash")
	}
	if frame(7, s, r) != frame(7, s, nil) {
		t.Fatal("expired")
	}
	s.Reactive = false
	if frame(5, s, r) != a {
		t.Fatal("toggle")
	}
}

func TestColourways(t *testing.T) {
	s := defaults()
	a := frame(2, s, nil)
	s.Hue = 120
	b := frame(2, s, nil)
	if a == b {
		t.Fatal("no rotation")
	}
	s.Hue = 360
	if frame(2, s, nil) != a {
		t.Fatal("wrap")
	}
	s.Hue = 180
	if frame(2, s, nil) == a {
		t.Fatal("no negative")
	}
}
