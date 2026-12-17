package main

import "testing"

func TestCollection(t *testing.T) {
	defaults := allDefaults()
	for i, s := range defaults {
		if s.Brightness != 1 {
			t.Fatal(i)
		}
		first := effectFrame(i, 0, 0, s, nil)
		changed := false
		for j := 1; j <= 1500; j++ {
			tt := float64(j) / 25
			f := effectFrame(i, tt, tt, s, nil)
			if f != first {
				changed = true
			}
			p := packets(f)
			if p[0][1] != 0xa1 {
				t.Fatal(i, j)
			}
		}
		if !changed {
			t.Fatal("static", i)
		}
		s.Hue = 120
		if effectFrame(i, 0, 0, s, nil) == first {
			t.Fatal("hue", i)
		}
	}
	if wrapEffect(-1) != effectCount-1 || wrapEffect(effectCount) != 0 {
		t.Fatal("wrap")
	}
}

func TestSpriteWhite(t *testing.T) {
	s := effectDefaults(3)
	s.Hue = 120
	for j := 0; j < 200; j++ {
		f := effectFrame(3, float64(j)/25, 0, s, nil)
		n := 0
		for _, k := range keys {
			if f[k.LED] != (RGB{255, 255, 255}) {
				n++
			}
		}
		if n < 1 || n > 2 {
			t.Fatal(j, n)
		}
	}
}
