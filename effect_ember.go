package main

import "math"

func emberDefaults() Settings {
	return Settings{1, 11, 6, .85, 1.1, true, true, 1, 0, RGB{255, 12, 0}, RGB{255, 103, 0}, RGB{255, 224, 35}}
}

func emberFrame(t, reactionTime float64, s Settings, r []Ripple) [144]RGB {
	var out [144]RGB
	interval := math.Max(.1, s.Interval)
	duration := math.Min(math.Max(.1, s.Travel), interval)
	p := math.Mod(t, interval)
	if p < 0 {
		p += interval
	}
	progress := p / duration
	envelope := smooth(p/.8) * smooth((duration-p)/.9)
	if p >= duration {
		envelope = 0
	}
	cycle := math.Floor(t / interval)
	flareX := 11.4 + 8.8*math.Sin(cycle*2.39996323+.5)
	flareY := 6.8 - 7.3*progress
	for _, k := range keys {
		x, y := k.X+k.W/2, k.Y+k.H/2
		height := clamp((6 - y) / 5.5)
		warp := .55*math.Sin(x*.48-t*.31) + .30*math.Sin(x*.94+t*.23)
		a := math.Sin(x*.83 + y*1.28 + t*.94 + warp)
		b := math.Sin(x*.31 + y*.72 + t*.53 + .65*math.Sin(x*.21-t*.31))
		cwave := math.Sin(x*1.36 - y*.47 + t*.67)
		heat := .55*a + .30*b + .15*cwave
		h := clamp(height + .15*heat*math.Sin(math.Pi*height))
		var c RGB
		if h < .5 {
			c = blend(s.Purple, s.Blue, smooth(h*2))
		} else {
			c = blend(s.Blue, s.Gold, smooth((h-.5)*2))
		}
		flicker := .78 + .19*heat + .03*math.Sin(x*2.11+y*.6+t*1.37)
		c = scale(c, flicker)
		if s.Solar && envelope > 0 {
			dx := x - flareX - .85*math.Sin(y*.88+progress*3)
			strength := gauss(dx, math.Max(.3, s.Width)*2.3) * gauss(y-flareY, 1.05) * envelope
			hot := blend(s.Blue, s.Gold, smooth(height))
			if height < .27 {
				hot = blend(s.Purple, s.Blue, height*1.8)
			}
			c = blend(c, hot, .66*strength)
			c = blend(c, RGB{255, 255, 255}, .13*strength*smooth((height-.55)/.45))
		}
		if s.Reactive {
			strongest := 0.0
			for _, q := range r {
				age := reactionTime - q.T
				if age < 0 || age >= s.Reaction {
					continue
				}
				f := age / s.Reaction
				d := math.Hypot(x-q.X, y-q.Y)
				if d > 3.5 {
					continue
				}
				flash := gauss(d, .32) * math.Exp(-age*8) * (1 - f)
				ring := gauss(d-3*f, .36+.12*f) * math.Pow(1-f, 1.8) * smooth((3.5-d)/.55)
				strongest = math.Max(strongest, math.Max(flash, ring))
			}
			c = blend(c, RGB{255, 255, 255}, strongest)
		}
		out[k.LED] = scale(c, s.Brightness)
	}
	return out
}
