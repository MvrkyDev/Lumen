package main

// ISO numpad subtract is non-extended scan 0x4a. The main hyphen is 0x0c.
const modeScan = 0x4a
const modeHoldSeconds = .5

type modeHold struct {
	down, fired bool
	since       float64
}

func (h *modeHold) event(scan int, released bool, t float64) bool {
	if scan != modeScan {
		return false
	}
	if released {
		changed := h.tick(t)
		*h = modeHold{}
		return changed
	}
	if !h.down {
		h.down = true
		h.since = t
		h.fired = false
	}
	return false
}

func (h *modeHold) tick(t float64) bool {
	if h.down && !h.fired && t-h.since >= modeHoldSeconds {
		h.fired = true
		return true
	}
	return false
}

func indicatorColor(effects bool) RGB {
	if effects {
		return RGB{255, 0, 0}
	}
	return RGB{0, 255, 0}
}

func modeFrame(f [144]RGB, effects bool) [144]RGB {
	for _, k := range keys {
		if k.Scan == modeScan {
			f[k.LED] = indicatorColor(effects)
			break
		}
	}
	return f
}

// VK_SUBTRACT + non-extended physical scan; leave injected and all other keys alone.
func isReservedMinus(vk, scan, flags uint32) bool {
	return vk == 0x6d && scan == modeScan && flags&0x13 == 0
}
