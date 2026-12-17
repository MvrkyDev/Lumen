package main

import (
	"math"
)

func voltDefaults() Settings {
	return Settings{1, 9, 4.2, .9, 1.05, true, true, 1, 0, RGB{12, 18, 42}, RGB{70, 145, 255}, RGB{255, 255, 255}}
}

var voltRoute []int

func lightningRoute() []int {
	if voltRoute == nil {
		voltRoute = buildRoute(71291)
	}
	return voltRoute
}

func voltFrame(t, reactionTime float64, s Settings, r []Ripple) [144]RGB {
	var out [144]RGB
	baseA := s.Purple
	baseB := RGB{24, 38, 76}
	glow := rotateHue(s.Blue, s.Hue)
	headColor := blend(RGB{255, 255, 255}, glow, .38)
	trailColor := glow
	branchColor := blend(glow, RGB{172, 96, 255}, .35)

	for _, k := range keys {
		x, y := k.X+k.W/2, k.Y+k.H/2
		cloud := .5 + .5*math.Sin(x*.34+y*.82-t*.28)
		cloud2 := .5 + .5*math.Sin(x*.91-y*.49+t*.43)
		mixv := .15 + .28*(.62*cloud+.38*cloud2)
		c := blend(baseA, baseB, mixv)
		flicker := .94 + .06*(.5+.5*math.Sin(t*.8+x*.17))*(.5+.5*math.Sin(t*1.7+y*.43))
		out[k.LED] = scale(c, s.Brightness*flicker)
	}

	if s.Solar {
		path := lightningRoute()
		stepDur := 0.12 + 0.06*s.Interval
		p := math.Mod(t/stepDur, float64(len(path)))
		if p < 0 {
			p += float64(len(path))
		}
		i := int(p)
		frac := smooth(p - float64(i))
		trailCount := 4 + int(math.Round((s.Travel-2)/2)) // ~4..7
		indices := make([]int, trailCount+2)
		for n := range indices {
			indices[n] = path[(i-n+len(path)*10)%len(path)]
		}

		aKey := keys[indices[0]]
		bKey := keys[path[(i+1)%len(path)]]
		ax, ay := aKey.X+aKey.W/2, aKey.Y+aKey.H/2
		bx, by := bKey.X+bKey.W/2, bKey.Y+bKey.H/2
		hx, hy := ax+(bx-ax)*frac, ay+(by-ay)*frac

		for _, k := range keys {
			x, y := k.X+k.W/2, k.Y+k.H/2
			d := math.Hypot(x-hx, y-hy)
			main := gauss(d, .52*math.Max(.55, s.Width))
			branch1 := gauss((x-(hx+.55))+(y-hy)*1.5, .42) * gauss(d, 1.7)
			branch2 := gauss((x-(hx-.65))-(y-hy)*1.3, .42) * gauss(d, 1.5)
			strike := clamp(main + .55*branch1 + .55*branch2)
			c := out[k.LED]
			c = blend(c, branchColor, .42*strike)
			c = blend(c, headColor, .88*main)
			if d < .3 {
				c = blend(c, RGB{255, 255, 255}, .55)
			}
			out[k.LED] = c
		}

		for n := 0; n < trailCount; n++ {
			idx := indices[n]
			intensity := math.Pow(.58, float64(n))
			col := blend(trailColor, RGB{255, 255, 255}, .20*math.Pow(.7, float64(n)))
			if n == 0 {
				col = blend(col, headColor, 1-frac)
			}
			out[keys[idx].LED] = blend(out[keys[idx].LED], col, .92*intensity)
		}
		if frac > 0 {
			out[bKey.LED] = blend(out[bKey.LED], headColor, .95*frac)
		}
	}

	if s.Reactive {
		for _, q := range r {
			age := reactionTime - q.T
			if age < 0 || age >= s.Reaction {
				continue
			}
			f := age / s.Reaction
			for _, k := range keys {
				x, y := k.X+k.W/2, k.Y+k.H/2
				d := math.Hypot(x-q.X, y-q.Y)
				if d > 3.2 {
					continue
				}
				flash := gauss(d, .28) * math.Exp(-age*8.5) * (1 - f)
				ring := gauss(d-2.6*f, .34+.12*f) * math.Pow(1-f, 1.65) * smooth((3.2-d)/.55)
				c := out[k.LED]
				c = blend(c, trailColor, .42*ring)
				c = blend(c, RGB{255, 255, 255}, flash+.3*ring)
				out[k.LED] = c
			}
		}
	}

	for i, c := range out {
		out[i] = scale(c, s.Brightness)
	}
	return out
}
