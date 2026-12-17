package main

import (
	"encoding/json"
	"math"
)

type librarySettings struct {
	Effect       int
	Profiles     [effectCount]Settings
	DialEffects  bool
	ReserveMinus bool
}

func decodeLibrary(b []byte) (librarySettings, error) {
	v := librarySettings{Profiles: allDefaults(), DialEffects: true}
	// Decode into a slice, since JSON decoding into a fixed array zeros absent slots.
	raw := struct {
		Effect       int
		Profiles     []Settings
		DialEffects  bool
		ReserveMinus bool
	}{DialEffects: true}
	if err := json.Unmarshal(b, &raw); err != nil {
		return v, err
	}
	v.Effect = validEffect(raw.Effect)
	v.DialEffects = raw.DialEffects
	v.ReserveMinus = raw.ReserveMinus
	for i, s := range raw.Profiles {
		if i >= effectCount {
			break
		}
		v.Profiles[i] = s
	}
	for i, s := range v.Profiles {
		s.Brightness = 1
		s.Speed = speedLimit(s.Speed)
		s.Interval = math.Max(4, math.Min(20, s.Interval))
		s.Reaction = math.Max(.3, math.Min(2.5, s.Reaction))
		s.Hue = wrapHue(s.Hue)
		if i == 3 {
			s.Travel = math.Max(.1, math.Min(.9, s.Travel))
			s.Width = math.Max(.3, math.Min(1, s.Width))
		} else {
			s.Travel = math.Max(2, math.Min(8, s.Travel))
			s.Width = math.Max(.3, math.Min(1.5, s.Width))
		}
		v.Profiles[i] = s
	}

	return v, nil
}
