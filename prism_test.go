package main

import (
	"math"
	"testing"
)

func TestHueRotation(t *testing.T) {
	for _, q := range []struct {
		c    RGB
		h    float64
		want RGB
	}{{RGB{255, 0, 0}, 120, RGB{0, 255, 0}}, {RGB{0, 0, 255}, -120, RGB{0, 255, 0}}, {RGB{30, 30, 30}, 155, RGB{30, 30, 30}}, {RGB{45, 20, 200}, 360, RGB{45, 20, 200}}, {RGB{0, 0, 0}, 90, RGB{0, 0, 0}}} {
		if got := rotateHue(q.c, q.h); got != q.want {
			t.Fatal(q, got)
		}
	}
	for i := 0; i < 256; i++ {
		c := RGB{uint8(i), uint8((i * 7) % 256), uint8((i * 13) % 256)}
		for j := 0; j < 24; j++ {
			v := rotateHue(c, float64(j)*15)
			max := func(c RGB) uint8 { return uint8(math.Max(float64(c.R), math.Max(float64(c.G), float64(c.B)))) }
			min := func(c RGB) uint8 { return uint8(math.Min(float64(c.R), math.Min(float64(c.G), float64(c.B)))) }
			if max(c) != max(v) || min(c) != min(v) {
				t.Fatal(c, v)
			}
		}
	}
}

func TestHueMotion(t *testing.T) {
	var m hueMotion
	m.shift(1, -1)
	if m.at(1) != 0 || wrapHue(m.at(2)) != 345 {
		t.Fatal(m)
	}
	m.shift(2, 1)
	if m.at(2) != -15 || m.at(3) != 0 {
		t.Fatal(m)
	}
	for i := 0; i < 24; i++ {
		m.shift(4+float64(i)*.01, 1)
	}
	if wrapHue(m.at(5)) != 0 {
		t.Fatal(m)
	}
	m.choose(6, 345)
	if math.Abs(m.at(7)-345) > 1e-8 {
		t.Fatal(m)
	}
}

func TestDialDecoder(t *testing.T) {
	var d dialDecoder
	abs := func(v byte) []byte { return []byte{3, 0, 0x0c, v, 0} }
	if d.event(abs(60)) != 0 || d.event(abs(70)) != 1 || d.event(abs(60)) != -1 || d.event(abs(60)) != 0 {
		t.Fatal(d)
	}
	if d.event([]byte{3, 0, 0xcc, 1, 1}) != 1 || d.event(abs(80)) != 0 || d.event([]byte{3, 0, 0xb, 0x27, 0}) != 0 || d.event([]byte{3, 0, 0xcc, 255, 1}) != -1 {
		t.Fatal(d)
	}
}

func TestTintFrames(t *testing.T) {
	s := defaults()
	for i := 0; i < 1000; i++ {
		f := frame(float64(i)/25, s, nil)
		if tintFrame(f, 360) != f {
			t.Fatal(i)
		}
		v := tintFrame(f, float64(i%24)*15)
		if i%24 != 0 && v == f {
			t.Fatal(i)
		}
		p := packets(v)
		if p[0][1] != 0xa1 {
			t.Fatal(i)
		}
	}
}
