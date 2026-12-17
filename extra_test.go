package main

import (
	"math"
	"testing"
)

func TestExtraEffects(t *testing.T) {
	for i := 7; i < effectCount; i++ {
		s := effectDefaults(i)
		k := keys[50]
		r := []Ripple{{k.X + k.W/2, k.Y + k.H/2, 5}}
		f := effectFrame(i, 2, 5, s, r)
		if f[k.LED] != (RGB{255, 255, 255}) {
			t.Fatal("reaction", i, f[k.LED])
		}
		if effectFrame(i, 2, 8, s, r) != effectFrame(i, 2, 8, s, nil) {
			t.Fatal("expired", i)
		}
		for n := 0; n < 24; n++ {
			s.Hue = float64(n * 15)
			f := effectFrame(i, math.Pi, 0, s, nil)
			if f == ([144]RGB{}) {
				t.Fatal("black", i, n)
			}
		}
	}
}
