package main

import "math"

// Only interpret the documented relative FX-wheel reports, never audio or typing.
func dialDelta(b []byte) int {
	if len(b) < 5 || b[0] != 3 || b[1] != 0 || b[2] != 0xcc || b[4] != 1 {
		return 0
	}
	switch b[3] {
	case 1:
		return 1
	case 255:
		return -1
	}
	return 0
}

func speedLimit(s float64) float64 {
	if math.IsNaN(s) || math.IsInf(s, 0) {
		return 1
	}
	return math.Max(.25, math.Min(3, s))
}

type sceneClock struct{ anchor, phase float64 }

func (c *sceneClock) at(t, speed float64) float64 { return c.phase + (t-c.anchor)*speed }
func (c *sceneClock) change(t, old float64)       { c.phase = c.at(t, old); c.anchor = t }
func (c *sceneClock) reset(t float64)             { c.phase = 0; c.anchor = t }
