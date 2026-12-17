package main

var effectNames = [...]string{"Solaris", "Abyss", "Ember", "Sprite", "Sunwake", "Volt", "Prism", "Aurora", "Matrix", "Orbit"}

const effectCount = len(effectNames)

func validEffect(i int) int {
	if i < 0 || i >= effectCount {
		return 0
	}
	return i
}

func wrapEffect(i int) int { return (i%effectCount + effectCount) % effectCount }
func effectDefaults(i int) Settings {
	switch i {
	case 0:
		return solarisDefaults()
	case 1:
		return abyssDefaults()
	case 2:
		return emberDefaults()
	case 3:
		return spriteDefaults()
	case 4:
		return sunwakeDefaults()
	case 5:
		return voltDefaults()
	case 7, 8, 9:
		return extraDefaults(i)
	default:
		return defaults()
	}
}

func effectFrame(i int, t, react float64, s Settings, r []Ripple) [144]RGB {
	h := s.Hue
	switch i {
	case 0:
		return tintFrame(solarisFrame(t, react, s, r), h)
	case 1:
		return tintFrame(abyssFrame(t, react, s, r), h)
	case 2:
		return tintFrame(emberFrame(t, react, s, r), h)
	case 3:
		return spriteFrame(t, react, s, nil)
	case 4:
		return tintFrame(sunwakeFrame(t, react, s, r), h)
	case 5:
		s.Hue = 0
		return tintFrame(voltFrame(t, react, s, r), h)
	case 7, 8, 9:
		return extraFrame(i, t, react, s, r)
	default:
		return frameAt(t, react, s, r)
	}
}

func allDefaults() (v [effectCount]Settings) {
	for i := range v {
		v[i] = effectDefaults(i)
	}
	return
}
