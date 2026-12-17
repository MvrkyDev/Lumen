package main

import (
	"math"
	"testing"
)

func TestDial(t *testing.T) {
	for _, v := range []struct {
		b []byte
		d int
	}{{[]byte{3, 0, 0xcc, 1, 1}, 1}, {[]byte{3, 0, 0xcc, 255, 1}, -1}, {[]byte{3, 0, 0xb, 0x27, 0}, 0}, {[]byte{3, 0, 0xcc, 1, 0}, 0}, {[]byte{3, 0, 0xc, 100, 0}, 0}, {nil, 0}} {
		if dialDelta(v.b) != v.d {
			t.Fatal(v)
		}
	}
}

func TestSceneClock(t *testing.T) {
	var c sceneClock
	c.change(10, 1)
	if c.at(10, 2) != 10 || c.at(11, 2) != 12 {
		t.Fatal(c)
	}
	c.change(11, 2)
	if c.at(15, .25) != 13 {
		t.Fatal(c)
	}
	c.reset(15)
	if c.at(15, 3) != 0 {
		t.Fatal(c)
	}
	if speedLimit(4) != 3 || speedLimit(-1) != .25 || speedLimit(math.NaN()) != 1 {
		t.Fatal("bounds")
	}
}

func TestIndependentRipples(t *testing.T) {
	s := defaults()
	s.Solar = false
	k := keys[4]
	r := []Ripple{{k.X + k.W/2, k.Y + k.H/2, 10}}
	for _, time := range []float64{1, 10, 20, 30} {
		f := frameAt(time, 10, s, r)
		if f[k.LED].G < 220 {
			t.Fatal("flash", f[k.LED])
		}
		if frameAt(time, 12, s, r) != frameAt(time, 12, s, nil) {
			t.Fatal("expired")
		}
	}
}
