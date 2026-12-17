package main

import (
	"encoding/json"
	"testing"
)

func TestMigrateSevenEffects(t *testing.T) {
	old := struct {
		Effect      int
		Profiles    []Settings
		DialEffects bool
	}{6, make([]Settings, 7), false}
	for i := range old.Profiles {
		old.Profiles[i] = effectDefaults(i)
	}
	old.Profiles[6].Hue = 135
	b, _ := json.Marshal(old)
	v, e := decodeLibrary(b)
	if e != nil || v.Effect != 6 || v.DialEffects || v.ReserveMinus || v.Profiles[6].Hue != 135 {
		t.Fatal(v, e)
	}
	for i := 7; i < effectCount; i++ {
		if v.Profiles[i] != effectDefaults(i) {
			t.Fatal("missing new defaults", i, v.Profiles[i])
		}
	}
	v.ReserveMinus = true
	b, _ = json.Marshal(v)
	r, e := decodeLibrary(b)
	if e != nil || !r.ReserveMinus {
		t.Fatal("reserve preference lost", e)
	}
}
