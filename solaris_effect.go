package main

import "math"

func solarisDefaults() Settings {
	return Settings{1, 9, 4.8, .52, 1.15, true, true, 1, 0, RGB{102, 17, 180}, RGB{19, 55, 173}, RGB{255, 194, 27}}
}

func solarisFrame(t, reactionTime float64, s Settings, r []Ripple) [144]RGB {
	var out [144]RGB
	for _, k := range keys {
		x, y := k.X+k.W/2, k.Y+k.H/2
		n := .5 + .5*math.Sin(x*.48+y*.73-t*.39)
		n2 := .5 + .5*math.Sin(x*.21-y*1.1+t*.24)
		c := blend(scale(s.Purple, .30), blend(s.Purple, s.Blue, n2), .25+.70*n)
		p := math.Mod(t, s.Interval)
		if s.Solar {
			if k.Sun {
				d := math.Hypot(x-20.3, y-4)
				a := .60 + .22*math.Cos(t*1.0) + .18*math.Exp(-p*2)
				c = blend(scale(s.Gold, .30), s.Gold, a*gauss(d, 1.15))
				if d < .1 {
					c = blend(c, blend(s.Gold, RGB{255, 255, 255}, .45), .4)
				}
			} else if x < 18.8 && p < s.Travel+.8 {
				center := 19.8 * (1 - p/s.Travel)
				beam := gauss(x-center, 1.0) * gauss(y-4, s.Width) * clamp(p*3) * clamp((s.Travel+.8-p)*2)
				c = blend(c, s.Gold, beam)
			}
		}
		if s.Reactive {
			for _, q := range r {
				age := reactionTime - q.T
				if age < 0 || age > s.Reaction {
					continue
				}
				d := math.Hypot(x-q.X, y-q.Y)
				v := gauss(d-age*2.0, .48) * math.Pow(1-age/s.Reaction, 1.5)
				if d < .2 {
					v = math.Max(v, math.Exp(-age*5))
				}
				if d > 2.5 {
					v = 0
				}
				c = blend(c, s.Gold, v)
			}
		}
		out[k.LED] = scale(c, s.Brightness)
	}
	return out
}
