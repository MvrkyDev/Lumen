package main

import "math"

func abyssDefaults() Settings {
	return Settings{1, 10, 7, .85, 1.6, true, true, 1, 0, RGB{32, 49, 194}, RGB{0, 225, 160}, RGB{255, 65, 115}}
}

func abyssFrame(t, reactionTime float64, s Settings, r []Ripple) [144]RGB {
	var out [144]RGB
	interval := math.Max(0.1, s.Interval)
	duration := math.Min(math.Max(0.1, s.Travel), interval)
	p := math.Mod(t, interval)
	if p < 0 {
		p += interval
	}
	progress := p / duration
	direction := 1.0
	if int64(math.Floor(t/interval))%2 != 0 {
		direction = -1
	}
	cx := -2.5 + 28*progress
	if direction < 0 {
		cx = 22.8 - cx
	}
	cy := 3.2 + 1.1*math.Sin(progress*2*math.Pi-.6)
	envelope := smooth(p/.7) * smooth((duration-p)/.7)
	if p >= duration {
		envelope = 0
	}
	for _, k := range keys {
		x, y := k.X+k.W/2, k.Y+k.H/2
		warp := .85*math.Sin(y*.71+t*.39) + .48*math.Sin(x*.32-t*.27)
		a := .5 + .5*math.Sin(x*.43+y*.92+warp-t*.65)
		b := .5 + .5*math.Sin(x*.23-y*1.22+t*.43)
		v := .5 + .5*math.Sin(x*.18+y*.51-t*.29)
		depth := scale(s.Purple, .17+.38*b)
		current := blend(s.Purple, s.Blue, .25+.75*v)
		c := blend(depth, current, .12+.78*math.Pow(a*b, .8))
		phase := float64(k.LED) * 2.39996323
		twinkle := math.Pow(.5+.5*math.Sin(t*(.85+.045*float64(k.LED%9))+phase), 15)
		c = blend(c, blend(s.Blue, RGB{218, 255, 241}, .65), .39*twinkle)
		if s.Solar && envelope > 0 {
			dx := (x - cx) * direction
			dy := y - cy
			width := math.Max(.3, s.Width)
			wake := 0.0
			if dx < 0 && dx > -10 {
				tail := -dx
				fade := smooth(tail/.7) * smooth((10-tail)/4)
				for i := -1; i <= 1; i++ {
					offset := float64(i) * (.52 + .14*tail)
					curve := offset + .7*math.Sin(tail*.78-progress*5+float64(i)*.8)
					wake = math.Max(wake, gauss(dy-curve, .34*width+.12)*fade)
				}
			}
			c = blend(c, s.Blue, .87*wake*envelope)
			mantle := gauss(dx, .98+width*.55) * gauss(dy, .8*width+.22)
			halo := gauss(dx, 2.05) * gauss(dy, 1.5*width+.3)
			c = blend(c, s.Blue, .40*halo*envelope)
			c = blend(c, s.Gold, .94*mantle*envelope)
			eye := gauss(dx-.36, .38) * gauss(dy, .39*width+.1)
			c = blend(c, blend(s.Gold, RGB{255, 247, 222}, .85), eye*envelope)
		}
		if s.Reactive {
			strongest := 0.0
			var touch RGB
			for _, q := range r {
				age := reactionTime - q.T
				if age < 0 || age >= s.Reaction {
					continue
				}
				f := age / s.Reaction
				d := math.Hypot(x-q.X, y-q.Y)
				if d > 4.6 {
					continue
				}
				radius := 4.0 * f
				ring := gauss(d-radius, .40+.16*f) * math.Pow(1-f, 1.25) * smooth((4.6-d)/.6)
				flash := gauss(d, .36) * math.Exp(-age*9) * smooth(1-f)
				strength := math.Max(ring, flash)
				if strength > strongest {
					strongest = strength
					touch = blend(blend(s.Blue, s.Gold, smooth(f*1.8)), RGB{230, 255, 247}, clamp(flash*.9))
				}
			}
			c = blend(c, touch, strongest)
		}
		out[k.LED] = scale(c, s.Brightness)
	}
	return out
}
