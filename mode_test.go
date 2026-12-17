package main

import "testing"

func TestModeHold(t *testing.T) {
	var h modeHold
	if h.event(0x0c, false, 0) || h.tick(1) || h.event(0x0c, true, 2) {
		t.Fatal("main hyphen must not toggle")
	}
	if h.event(modeScan, false, 2) || h.event(modeScan, true, 2.49) || h.tick(3) {
		t.Fatal("short tap")
	}
	if h.event(modeScan, false, 4) || h.event(modeScan, false, 4.4) || h.tick(4.49) || !h.tick(4.5) {
		t.Fatal("half second hold or repeat")
	}
	if h.tick(5) || h.event(modeScan, false, 6) || h.tick(7) || h.event(modeScan, true, 8) {
		t.Fatal("one toggle per hold")
	}
	if h.event(modeScan, false, 9) || !h.event(modeScan, true, 9.5) || h.tick(10) {
		t.Fatal("release fallback")
	}
	h.event(modeScan, false, 11)
	h = modeHold{}
	if h.tick(20) {
		t.Fatal("disconnect reset")
	}
}

func TestModeIndicator(t *testing.T) {
	count := 0
	led := -1
	for _, k := range keys {
		if k.Scan == modeScan {
			count++
			led = k.LED
			if k.Name != "-" || k.X < 21 || k.Y != 1.5 {
				t.Fatal(k)
			}
		}
	}
	if count != 1 {
		t.Fatal(count)
	}
	for i, s := range allDefaults() {
		for j := 0; j < 24; j++ {
			s.Hue = float64(j) * 15
			for _, tm := range []float64{0, .5, 1, 4, 8, 12} {
				f := effectFrame(i, tm, tm, s, []Ripple{{22.3, 2, tm}})
				for _, effects := range []bool{true, false} {
					g := modeFrame(f, effects)
					for k, v := range f {
						if k == led {
							if g[k] != indicatorColor(effects) {
								t.Fatal(i, j, k)
							}
						} else if g[k] != v {
							t.Fatal("indicator leaked", i, j, k)
						}
					}
				}
			}
		}
	}
	t.Logf("reserved LED %d; all effects, 24 colourways, both modes", led)
}

func TestReserveMinus(t *testing.T) {
	for _, q := range []struct {
		vk, scan, flags uint32
		want            bool
	}{
		{0x6d, 0x4a, 0, true}, {0x6d, 0x4a, 0x80, true}, {0x6d, 0x4a, 0x20, true},
		{0xbd, 0x0c, 0, false}, {0x6d, 0x4a, 1, false}, {0x6d, 0x4a, 0x10, false}, {0x6d, 0x4a, 2, false}, {0x6a, 0x37, 0, false},
	} {
		if isReservedMinus(q.vk, q.scan, q.flags) != q.want {
			t.Fatal(q)
		}
	}
}
