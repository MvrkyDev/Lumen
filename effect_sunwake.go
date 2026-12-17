package main

import "math"

func sunwakeDefaults() Settings {
	return Settings{1, 8.5, 5.8, .78, 1.2, true, true, 1, 0, RGB{0, 58, 170}, RGB{126, 216, 255}, RGB{255, 221, 74}}
}

func sunwakeFrame(t, reactionTime float64, s Settings, r []Ripple) [144]RGB {
	var out [144]RGB
	interval := math.Max(.1, s.Interval)
	duration := math.Min(math.Max(.1, s.Travel), interval)
	p := math.Mod(t, interval)
	if p < 0 {
		p += interval
	}
	progress := p / duration
	envelope := smooth(p/.9) * smooth((duration-p)/1.0)
	if p >= duration {
		envelope = 0
	}
	waveY := 6.35 - 6.1*progress
	for _, k := range keys {
		x, y := k.X+k.W/2, k.Y+k.H/2
		h := clamp((6 - y) / 5.5) // 0 bottom, 1 top

		base := blend(s.Purple, s.Blue, smooth(math.Pow(h, .62)))
		if h > .55 {
			base = blend(base, RGB{205, 244, 255}, smooth((h-.55)/.45)*.45)
		}
		waterBias := 1 - h
		shimmer := .08*math.Sin(x*.55+t*.55+y*.15) + .06*math.Sin(x*1.08-t*.77+y*.42)
		base = blend(base, RGB{60, 172, 255}, clamp((.18+shimmer)*waterBias))
		c := base

		if s.Solar {
			sunCore := gauss(x-20.9, 1.05) * gauss(y+.12, .78)
			rayDown := gauss(y-(.18+.16*x), .24) * gauss(x-18.9, 2.7)
			rayLeft := gauss(y-.28, .22) * gauss(x-18.7, 2.5)
			rayDiag := gauss((x-19.5)+(y-.55)*1.8, .42) * gauss(x-19.1, 2.2)
			sunGlow := clamp(sunCore + .55*rayDown + .42*rayLeft + .34*rayDiag)
			c = blend(c, s.Gold, .86*sunGlow)
			c = blend(c, RGB{255, 248, 214}, .28*sunGlow)
		}

		if s.Solar && envelope > 0 {
			crestOffset := .42*math.Sin(x*.72+t*1.05) + .18*math.Sin(x*1.57-t*.61)
			crest := gauss(y-(waveY+crestOffset), math.Max(.22, s.Width))
			wash := gauss(y-(waveY+crestOffset+0.52), math.Max(.32, s.Width)*1.45)
			foam := gauss(y-(waveY+crestOffset-.05), .22)
			c = blend(c, RGB{88, 196, 255}, .52*crest*envelope)
			c = blend(c, RGB{40, 118, 232}, .34*wash*envelope)
			c = blend(c, RGB{225, 248, 255}, .18*foam*envelope)
		}

		if s.Reactive {
			strongest := 0.0
			core := 0.0
			for _, q := range r {
				age := reactionTime - q.T
				if age < 0 || age >= s.Reaction {
					continue
				}
				f := age / s.Reaction
				d := math.Hypot(x-q.X, y-q.Y)
				if d > 3.6 {
					continue
				}
				flash := gauss(d, .30) * math.Exp(-age*8.5) * (1 - f)
				ring := gauss(d-2.9*f, .34+.12*f) * math.Pow(1-f, 1.7) * smooth((3.6-d)/.6)
				if ring > strongest {
					strongest = ring
				}
				if flash > core {
					core = flash
				}
			}
			c = blend(c, s.Gold, strongest)
			c = blend(c, RGB{255, 246, 178}, core*.75)
		}
		out[k.LED] = scale(c, s.Brightness)
	}
	return out
}
