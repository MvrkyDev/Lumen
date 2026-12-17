package main

import "math"

func extraDefaults(i int) Settings {
	s := defaults()
	s.Hue = 0
	s.Brightness = 1
	s.Speed = 1
	s.Solar = true
	s.Reactive = true
	s.Reaction = 1.1
	switch i {
	case 7:
		s.Purple = RGB{19, 12, 62}
		s.Blue = RGB{12, 245, 155}
		s.Gold = RGB{171, 62, 255}
	case 8:
		s.Purple = RGB{1, 18, 7}
		s.Blue = RGB{0, 225, 68}
		s.Gold = RGB{192, 255, 209}
	case 9:
		s.Purple = RGB{12, 15, 49}
		s.Blue = RGB{49, 167, 255}
		s.Gold = RGB{255, 84, 133}
	}
	return s
}

func extraFrame(i int, t, react float64, s Settings, r []Ripple) [144]RGB {
	var out [144]RGB
	a, b, c := rotateHue(s.Purple, s.Hue), rotateHue(s.Blue, s.Hue), rotateHue(s.Gold, s.Hue)
	for _, k := range keys {
		x, y := k.X+k.W/2, k.Y+k.H/2
		col := a
		if s.Solar {
			switch i {
			case 7:
				ridge := 2.5 + 1.1*math.Sin(x*.29+t*.24) + .45*math.Sin(x*.76-t*.29)
				curtain := gauss(y-ridge, 1.15) * (.55 + .45*math.Pow(.5+.5*math.Sin(x*.68+t*.47), 2))
				second := gauss(y-ridge-1.65, .8) * (.4 + .6*(.5+.5*math.Sin(x*.38-t*.32)))
				col = blend(col, b, curtain)
				col = blend(col, c, .85*second)
				col = blend(col, RGB{210, 255, 249}, .22*math.Pow(curtain, 3))
			case 8:
				column := math.Floor(x + .5)
				phase := math.Mod(t*(1.15+.65*(.5+.5*math.Sin(column*2.3)))+column*3.719, 14)
				if phase < 0 {
					phase += 14
				}
				delta := phase - 1.5 - y
				tail := smooth(delta/.3) * smooth((4.2-delta)/2.9)
				head := gauss(delta, .38)
				col = blend(col, b, .85*tail)
				col = blend(col, c, head)
			case 9:
				theta := t * .48
				cx, cy := 11.4, 3.25
				for n := 0; n < 2; n++ {
					for j := 10; j >= 0; j-- {
						angle := theta + float64(n)*math.Pi - float64(j)*.105
						px := cx + 9.2*math.Cos(angle)
						py := cy + 2.55*math.Sin(angle)
						d := math.Hypot(x-px, (y-py)*1.25)
						tint := b
						if n == 1 {
							tint = c
						}
						if j == 0 {
							tint = blend(tint, RGB{255, 255, 255}, .45)
						}
						col = blend(col, tint, gauss(d, .66)*math.Pow(.79, float64(j)))
					}
				}
				star := math.Pow(.5+.5*math.Sin(float64(k.LED)*2.399+t*.81), 18)
				col = blend(col, RGB{177, 199, 255}, .22*star)
			}
		}
		if s.Reactive && s.Reaction > 0 {
			strength := 0.
			for _, q := range r {
				age := react - q.T
				if age < 0 || age >= s.Reaction {
					continue
				}
				f := age / s.Reaction
				d := math.Hypot(x-q.X, y-q.Y)
				if d > 3.5 {
					continue
				}
				v := math.Max(gauss(d, .3)*math.Exp(-age*7)*(1-f), gauss(d-2.8*f, .4)*math.Pow(1-f, 1.6)*smooth((3.5-d)/.6))
				strength = math.Max(strength, v)
			}
			col = blend(col, RGB{255, 255, 255}, strength)
		}
		out[k.LED] = scale(col, s.Brightness)
	}
	return out
}
