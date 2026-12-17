package main

import (
	"encoding/json"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var user = systemDLL("user32.dll")
var gdi = systemDLL("gdi32.dll")

var up = map[string]*syscall.LazyProc{}
var gp = map[string]*syscall.LazyProc{}

//go:uintptrescapes
func u(n string, args ...uintptr) uintptr {
	p := up[n]
	if p == nil {
		p = user.NewProc(n)
		up[n] = p
	}
	r, _, _ := p.Call(args...)
	return r
}

//go:uintptrescapes
func g(n string, args ...uintptr) uintptr {
	p := gp[n]
	if p == nil {
		p = gdi.NewProc(n)
		gp[n] = p
	}
	r, _, _ := p.Call(args...)
	return r
}

type rect struct{ L, T, R, B int32 }
type point struct{ X, Y int32 }
type message struct {
	H       uintptr
	Msg     uint32
	W, L    uintptr
	T       uint32
	P       point
	Private uint32
}
type paint struct {
	DC              uintptr
	Erase           int32
	R               rect
	Restore, Update int32
	Reserved        [32]byte
}
type wc struct {
	Size, Style                uint32
	Proc                       uintptr
	ClsExtra, WndExtra         int32
	Instance, Icon, Cursor, Bg uintptr
	Menu, Name                 *uint16
	Small                      uintptr
}

var hwnd uintptr
var effect = 0
var profiles = allDefaults()
var cfg = profiles[0]
var dialEffects = true
var ripples []Ripple
var down = map[int]bool{}
var status = "Preview mode | connect when ready"
var active = false
var pending = false
var stopAfterConnect bool

func suspendLighting() {
	if exitRequested {
		return
	}
	if pending {
		stopAfterConnect = !active
	} else if active {
		toggleConnection()
	}
}

var commands = make(chan bool, 1)
var results = make(chan string, 4)
var frames = make(chan [144]RGB, 1)
var paused = false
var frozen float64
var timeOffset float64
var lastW, lastH int32 = 1000, 570
var rawRegistered = false
var fxRegistered bool
var fxCollections []rawCollection
var scene sceneClock

var hue hueMotion
var minusHold modeHold
var dirtyAt float64 = -1

func markDirty()      { dirtyAt = elapsed() }
func toggleDialMode() { dialEffects = !dialEffects; markDirty(); u("InvalidateRect", hwnd, 0, 0) }

func shiftHue(d int)      { hue.shift(elapsed(), d); cfg.Hue = wrapHue(hue.to); markDirty() }
func selectHue(v float64) { hue.choose(elapsed(), v); cfg.Hue = wrapHue(v); markDirty() }
func rendered(t float64) [144]RGB {
	v := cfg
	v.Hue = hue.at(elapsed())
	return modeFrame(effectFrame(effect, scene.at(t, v.Speed), t, v, ripples), dialEffects)
}

var fonts = map[int]uintptr{}

func configPath() string {
	d, e := os.UserConfigDir()
	if e != nil {
		return ""
	}
	return filepath.Join(d, "Lumen", "collection-settings.json")
}

func save() {
	profiles[effect] = cfg
	p := configPath()
	if p == "" || os.MkdirAll(filepath.Dir(p), 0700) != nil {
		status = "Settings folder unavailable"
		dirtyAt = -1
		return
	}
	b, err := json.MarshalIndent(librarySettings{effect, profiles, dialEffects, reserveMinus}, "", "  ")
	dirtyAt = -1
	if err != nil {
		status = "Invalid settings"
		return
	}
	if e := writeSettings(p, b); e != nil {
		status = "Settings save failed: " + e.Error()
	}
}

func load() {
	path := configPath()
	if path == "" {
		return
	}
	f, e := os.Open(path)
	// Read the previous settings only if Lumen has no folder yet.
	if os.IsNotExist(e) {
		dir := filepath.Dir(path)
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			f, e = os.Open(filepath.Join(filepath.Dir(dir), "Flywheel Lumen", filepath.Base(path)))
		}
	}
	if e != nil {
		return
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 65537))
	if len(b) > 65536 {
		return
	}
	if e != nil {
		return
	}
	v, e := decodeLibrary(b)
	if e != nil {
		return
	}
	profiles = v.Profiles
	effect = validEffect(v.Effect)
	cfg = profiles[effect]
	hue = hueMotion{from: cfg.Hue, to: cfg.Hue}
	dialEffects = v.DialEffects
	reserveMinus = v.ReserveMinus
}

func changeEffect(i int) {
	i = wrapEffect(i)
	if i == effect || exitRequested {
		return
	}
	profiles[effect] = cfg
	effect = i
	cfg = profiles[i]
	hue = hueMotion{from: cfg.Hue, to: cfg.Hue}
	scene.reset(now())
	clear(down)
	clear(ripples)
	ripples = nil
	// Keep raw input registered across effect changes; a held minus must not re-arm.
	markDirty()
	u("InvalidateRect", hwnd, 0, 0)
}

func now() float64 {
	if paused {
		return frozen
	}
	return elapsed() - timeOffset
}

func togglePause() {
	if paused {
		timeOffset = elapsed() - frozen
		paused = false
	} else {
		frozen = now()
		paused = true
		clear(ripples)
		ripples = nil
		clear(down)
	}
}

func worker() {
	var session lightingSession
	control := func(on bool) {
		// Discard any queued frame from the previous session.
		select {
		case <-frames:
		default:
		}
		if on {
			results <- session.start(func() (lightingDevice, error) {
				d, e := openDevice()
				if e == nil {
					select {
					case <-endpoints:
					default:
					}
					endpoints <- d.fxEndpoints
				}
				return d, e
			})
		} else {
			results <- session.stop()
		}
	}
	for {
		// Prefer a pending control command to a lighting frame.
		select {
		case on := <-commands:
			control(on)
			continue
		default:
		}
		select {
		case on := <-commands:
			control(on)
		case c := <-frames:
			if result := session.write(c); result != "" {
				results <- result
			}
		}
	}
}

func raw(on bool) {
	registerFX(on && active && !exitRequested)
	clear(ripples)
	ripples = nil
	type rid struct {
		Page, Usage uint16
		Flags       uint32
		Target      uintptr
	}
	v := rid{1, 6, 0x100, hwnd}
	if !on {
		v.Flags = 1
		v.Target = 0
	}
	rawRegistered = u("RegisterRawInputDevices", uintptr(unsafe.Pointer(&v)), 1, unsafe.Sizeof(v)) != 0 && on
	down = map[int]bool{}
	minusHold = modeHold{}

	syncMinusHook(on && active && !exitRequested)
}

func rawEvent(l uintptr) {
	if !active || pending || exitRequested || (!rawRegistered && !fxRegistered) {
		return
	}
	var n uint32
	u("GetRawInputData", l, 0x10000003, 0, uintptr(unsafe.Pointer(&n)), 24)
	if n < 24 || n > 65536 {
		return
	}
	b := make([]byte, n)
	defer clear(b)
	if u("GetRawInputData", l, 0x10000003, uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&n)), 24) != uintptr(n) {
		return
	}
	kind := *(*uint32)(unsafe.Pointer(&b[0]))
	if kind == 2 && fxRegistered {
		handleFX(b)
		return
	}
	if kind != 1 || n < 40 || !rawRegistered {
		return
	}
	h := *(*uintptr)(unsafe.Pointer(&b[8]))
	if !isFXDevice(h) {
		return
	}

	sc := int(*(*uint16)(unsafe.Pointer(&b[24])))
	flags := *(*uint16)(unsafe.Pointer(&b[26]))
	if flags&2 != 0 {
		sc |= 0x100
	}
	if flags&4 != 0 {
		sc |= 0x200
	}
	if sc == modeScan {
		if minusHook != 0 {
			return
		}
		if minusHold.event(sc, flags&1 != 0, elapsed()) {
			toggleDialMode()
		}
		return
	}
	if flags&1 != 0 {
		delete(down, sc)
		return
	}
	if paused || !cfg.Reactive || effect == 3 || down[sc] {
		return
	}

	for _, k := range keys {
		if k.Scan == sc && sc != 0 {
			down[sc] = true
			pulse(k)
			break
		}
	}
}

func pulse(k Key) {
	if paused {
		return
	}
	if len(ripples) == 40 {
		copy(ripples, ripples[1:])
		ripples = ripples[:39]
	}
	ripples = append(ripples, Ripple{k.X + k.W/2, k.Y + k.H/2, now()})

}

func rgb(c RGB) uintptr {
	return uintptr(c.R) | uintptr(c.G)<<8 | uintptr(c.B)<<16
}

func fill(dc uintptr, x, y, w, h int32, c RGB) {
	if w <= 0 || h <= 0 {
		return
	}
	r := rect{x, y, x + w, y + h}
	b := g("CreateSolidBrush", rgb(c))
	u("FillRect", dc, uintptr(unsafe.Pointer(&r)), b)
	g("DeleteObject", b)
}

func font(size int) uintptr {
	if f := fonts[size]; f != 0 {
		return f
	}
	f := g("CreateFontW", uintptr(-size), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(utf("Segoe UI"))))
	fonts[size] = f
	return f
}

func text(dc uintptr, s string, x, y int32, size int, c RGB) {
	g("SetBkMode", dc, 1)
	g("SetTextColor", dc, rgb(c))
	old := g("SelectObject", dc, font(size))
	b, _ := syscall.UTF16FromString(s)
	g("TextOutW", dc, uintptr(x), uintptr(y), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)-1))
	g("SelectObject", dc, old)
}

var bg = RGB{13, 16, 25}
var panel = RGB{21, 25, 37}
var white = RGB{238, 241, 250}
var muted = RGB{145, 157, 180}
var accent = RGB{133, 110, 255}
var edge = RGB{43, 49, 65}

func rounded(dc uintptr, x, y, w, h, r int32, c RGB) {
	if w <= 0 || h <= 0 {
		return
	}
	brush := g("CreateSolidBrush", rgb(c))
	oldB := g("SelectObject", dc, brush)
	oldP := g("SelectObject", dc, g("GetStockObject", 8))
	g("RoundRect", dc, uintptr(x), uintptr(y), uintptr(x+w), uintptr(y+h), uintptr(r), uintptr(r))
	g("SelectObject", dc, oldP)
	g("SelectObject", dc, oldB)
	g("DeleteObject", brush)
}

func centerText(dc uintptr, s string, x, y, w int32, size int, c RGB) {
	old := g("SelectObject", dc, font(size))
	b, _ := syscall.UTF16FromString(s)
	var p point
	g("GetTextExtentPoint32W", dc, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)-1), uintptr(unsafe.Pointer(&p)))
	g("SelectObject", dc, old)
	text(dc, s, x+(w-p.X)/2, y, size, c)
}

func button(dc uintptr, x, y, w int32, label string, on bool) {
	c := RGB{32, 38, 52}
	if on {
		c = RGB{64, 52, 112}
	}
	rounded(dc, x, y, w, 36, 10, c)
	centerText(dc, label, x, y+8, w, 15, white)
}

func layout() (float64, float64, float64) { return math.Min(float64(lastW-64)/22.8, 42), 32, 164 }

var effectDescriptions = [...]string{"Solar pulse", "Ocean life", "Living flame", "Wandering light", "Sea & sun", "Electric trail", "Colour pulse", "Northern lights", "Digital rain", "Orbiting lights"}

func draw(dc uintptr) {
	fill(dc, 0, 0, lastW, lastH, bg)
	text(dc, "LUMEN", 26, 17, 30, white)
	text(dc, "mvrkydev", 28, 52, 12, muted)
	connectedLabel := "Keyboard offline"
	dot := RGB{132, 142, 164}
	if active {
		connectedLabel = "Vulcan 100 connected"
		dot = RGB{61, 215, 141}
	}
	if pending {
		connectedLabel = "Connecting..."
		if active || exitRequested {
			connectedLabel = "Disconnecting..."
		}
		dot = RGB{246, 185, 76}
	}
	rounded(dc, 742, 24, 232, 34, 16, panel)
	rounded(dc, 756, 37, 9, 9, 9, dot)
	text(dc, connectedLabel, 775, 31, 14, white)
	for i, n := range effectNames {
		x := int32(26 + i*95)
		c := panel
		if i == effect {
			c = RGB{42, 36, 67}
		}
		rounded(dc, x, 82, 88, 61, 12, c)
		if i == effect {
			rounded(dc, x+1, 82, 4, 61, 4, accent)
		}
		d := profiles[i]
		if i == effect {
			d = cfg
		}
		for j, col := range []RGB{d.Purple, d.Blue, d.Gold} {
			rounded(dc, x+12+int32(j)*13, 92, 11, 7, 4, rotateHue(col, d.Hue))
		}
		text(dc, n, x+9, 107, 15, white)
		if i == effect {
			rounded(dc, x+72, 93, 7, 7, 7, accent)
		}
	}
	rounded(dc, 16, 151, lastW-32, 268, 16, panel)
	unit, ox, oy := layout()
	c := rendered(now())
	for _, k := range keys {
		x := int32(ox + k.X*unit)
		y := int32(oy + k.Y*unit*.87)
		w := int32(k.W*unit) - 3
		h := int32(k.H*unit*.87) - 3
		v := c[k.LED]
		rounded(dc, x, y, w, h, 6, v)
		cap := RGB{24, 28, 40}
		if k.Scan == modeScan {
			cap = blend(cap, v, .30)
		}
		rounded(dc, x+3, y+3, w-6, h-6, 5, cap)
		centerText(dc, k.Name, x, y+(h-15)/2, w, 13, blend(v, white, .60))
	}
	text(dc, effectNames[effect]+"  /  "+effectDescriptions[effect], 28, 429, 16, white)
	text(dc, "COLOURWAY", 28, 460, 11, muted)
	for i := 0; i < 24; i++ {
		x := int32(28 + i*23)
		col := rotateHue(cfg.Blue, float64(i)*15)
		rounded(dc, x, 480, 19, 19, 6, col)
		if int(math.Round(cfg.Hue/15))%24 == i {
			rounded(dc, x, 502, 19, 3, 3, white)
		}
	}
	button(dc, 588, 468, 82, "Original", false)
	rounded(dc, 687, 427, 287, 79, 13, panel)
	text(dc, "DIAL MODE", 700, 436, 11, muted)
	for i, label := range []string{"Effects", "Colours"} {
		xx := int32(700 + i*131)
		sel := (i == 0) == dialEffects
		col := RGB{32, 38, 52}
		if sel {
			col = blend(col, indicatorColor(i == 0), .19)
		}
		rounded(dc, xx, 456, 124, 30, 8, col)
		rounded(dc, xx+9, 467, 8, 8, 8, indicatorColor(i == 0))
		text(dc, label, xx+23, 462, 14, white)
	}
	text(dc, "Hold numpad - for 0.5s", 700, 489, 11, muted)
	fill(dc, 26, 514, lastW-52, 1, edge)
	button(dc, 26, 522, 132, map[bool]string{true: "Disconnect", false: "Connect"}[active], false)
	button(dc, 168, 522, 82, map[bool]string{true: "Resume", false: "Pause"}[paused], paused)
	button(dc, 758, 522, 103, "Hide to tray", false)
	button(dc, 871, 522, 103, "Exit", false)
	label := "Reserve numpad -: Off"
	if reserveMinus {
		label = "Reserve numpad -: On"
		if active && minusHook == 0 {
			label = "Reserve -: unavailable"
		}
	}
	button(dc, 265, 522, 206, label, reserveMinus)
}

func click(x, y int32) {
	if exitRequested {
		return
	}
	if y >= 24 && y < 58 && x >= 742 && x < 974 {
		if !pending {
			warn(status)
		}
		return
	}
	if y >= 82 && y < 143 && x >= 26 {
		i := int((x - 26) / 95)
		if i < effectCount && (x-26)%95 < 88 {
			changeEffect(i)
		}
		return
	}
	if y >= 456 && y < 486 && x >= 700 && x < 955 {
		v := x < 824
		if v != dialEffects {
			toggleDialMode()
		}
		return
	}
	if y >= 480 && y < 506 && x >= 28 && x < 580 {
		i := int((x - 28) / 23)
		if i < 24 {
			selectHue(float64(i) * 15)
		}
		return
	}
	if y >= 468 && y < 504 && x >= 588 && x < 670 {
		selectHue(0)
		return
	}
	if y >= 522 && y < 558 {
		switch {
		case x >= 26 && x < 158:
			toggleConnection()
		case x >= 168 && x < 250:
			togglePause()
		case x >= 265 && x < 471:
			minusHold = modeHold{}
			reserveMinus = !reserveMinus
			syncMinusHook(active && !pending && !exitRequested)
			markDirty()
		case x >= 758 && x < 861:
			hideWindow()
		case x >= 871 && x < 974:
			requestExit()
		}
		return
	}
	unit, ox, oy := layout()
	for _, k := range keys {
		if float64(x) >= ox+k.X*unit && float64(x) < ox+(k.X+k.W)*unit && float64(y) >= oy+k.Y*unit*.87 && float64(y) < oy+(k.Y+k.H)*unit*.87 {
			if k.Scan == modeScan {
				toggleDialMode()
			} else if effect != 3 && cfg.Reactive {
				pulse(k)
			}
			return
		}
	}
}

func wnd(h uintptr, m uint32, w, l uintptr) uintptr {
	if taskbarCreated != 0 && m == taskbarCreated {
		trayAdded = false
		if !addTray() && u("IsWindowVisible", h) == 0 {
			restoreWindow()
		}
		return 0
	}
	switch m {
	case 0x218: // WM_POWERBROADCAST
		if w == 4 {
			suspendLighting()
		}
		return 1
	case 0x11: // WM_QUERYENDSESSION
		if dirtyAt >= 0 {
			save()
		}
		suspendLighting()
		return 1
	case 0x10: // WM_CLOSE: keep rendering in the tray
		hideWindow()
		return 0
	case trayHideMessage:
		if u("IsIconic", h) != 0 && u("IsWindowVisible", h) != 0 {
			hideWindow()
		}
		return 0
	case 0x112: // system menu and minimize button
		if w&0xfff0 == 0xf020 {
			hideWindow()
			return 0
		}
		if w == menuExit {
			requestExit()
			return 0
		}
	case trayMessage:
		switch uint32(l) & 0xffff {
		case 0x202, 0x203, 0x400, 0x401:
			restoreWindow()
		case 0x205, 0x7b:
			trayMenu()
		}
		return 0
	case 2:
		removeTray()
		raw(false)
		u("KillTimer", h, 1)
		u("PostQuitMessage", 0)
		return 0
	case 5:
		if w == 1 {
			u("PostMessageW", h, trayHideMessage, 0, 0)
		}
		if w != 1 {
			lastW = int32(l & 0xffff)
			lastH = int32((l >> 16) & 0xffff)
		}
		return 0
	case 0x14:
		return 1
	case 0xf:
		var ps paint
		dc := u("BeginPaint", h, uintptr(unsafe.Pointer(&ps)))
		if lastW > 0 && lastH > 0 {
			mem := g("CreateCompatibleDC", dc)
			bmp := g("CreateCompatibleBitmap", dc, uintptr(lastW), uintptr(lastH))
			old := g("SelectObject", mem, bmp)
			draw(mem)
			g("BitBlt", dc, 0, 0, uintptr(lastW), uintptr(lastH), mem, 0, 0, 0x00cc0020)
			g("SelectObject", mem, old)
			g("DeleteObject", bmp)
			g("DeleteDC", mem)
		}
		u("EndPaint", h, uintptr(unsafe.Pointer(&ps)))
		return 0
	case 0x201:
		click(int32(int16(l&0xffff)), int32(int16(l>>16)))
		return 0
	case 0xff:
		rawEvent(l)
		return u("DefWindowProcW", h, uintptr(m), w, l)
	case 0x113:
		select {
		case s := <-results:
			// A USB write failure may arrive just before a queued disconnect.
			// During exit, wait specifically for the worker's STOPPED reply.
			if (exitStopSent || (pending && active)) && !strings.HasPrefix(s, "STOPPED:") {
				status = s
				if strings.Contains(s, "release failed") {
					exitWarning = s
				}
				return 0
			}
			pending = false
			minusHold = modeHold{}
			active = strings.HasPrefix(s, "CONNECTED")
			if active {
				select {
				case connectedFX = <-endpoints:
				default:
				}
				decoder = dialDecoder{}
				lastDialSource = ""
			}
			status = s
			if exitRequested {
				if strings.Contains(s, "release failed") {
					exitWarning = s
				}
				if exitStopSent {
					if exitWarning != "" {
						warn(exitWarning)
					}
					u("DestroyWindow", h)
				} else {
					continueExit()
				}
				return 0
			}
			if stopAfterConnect {
				stopAfterConnect = false
				if active {
					toggleConnection()
					return 0
				}
			}
			if exitWarning != "" {
				status = exitWarning
				exitWarning = ""
			}
			raw(active)
			if active && !fxRegistered && len(directFX) == 0 {
				status += " | FX input unavailable"
			}
			if active && !rawRegistered {
				status += " | reactive input unavailable"
			}
		default:
		}
		drainFX()
		if hookToggled {
			hookToggled = false
			if active && !pending && !exitRequested {
				toggleDialMode()
			}
		}
		if active && !pending && !exitRequested && minusHold.tick(elapsed()) {
			toggleDialMode()
		}
		if dirtyAt >= 0 && elapsed()-dirtyAt > .75 && !exitRequested {
			save()
		}
		t := now()
		j := 0
		for _, q := range ripples {
			if t-q.T <= cfg.Reaction && t >= q.T {
				ripples[j] = q
				j++
			}
		}
		clear(ripples[j:])
		ripples = ripples[:j]
		if active && !pending && !exitRequested {
			c := rendered(t)
			select {
			case frames <- c:
			default:
			}
		}
		if u("IsWindowVisible", h) != 0 && u("IsIconic", h) == 0 {
			u("InvalidateRect", h, 0, 0)
		}
		return 0
	}
	return u("DefWindowProcW", h, uintptr(m), w, l)
}

func main() {
	runtime.LockOSThread()
	// Keep the same lock so v1.3.0 cannot open the keyboard at the same time.
	mutex, _, err := kernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(utf("Local\\FlywheelLumen-Vulcan100"))))
	if mutex == 0 {
		warn("Could not create single-instance lock.")
		return
	}
	defer syscall.CloseHandle(syscall.Handle(mutex))
	if err == syscall.Errno(183) {
		warn("Lumen is already running. Open it from the system tray and exit before starting another edition.")
		return
	}
	load()
	go worker()
	inst, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	name := utf("LumenWindow")
	cl := wc{Size: uint32(unsafe.Sizeof(wc{})), Proc: syscall.NewCallback(wnd), Instance: inst, Cursor: u("LoadCursorW", 0, 32512), Name: name}
	if u("RegisterClassExW", uintptr(unsafe.Pointer(&cl))) == 0 {
		return
	}
	var r = rect{0, 0, 1000, 570}
	u("AdjustWindowRect", uintptr(unsafe.Pointer(&r)), 0x00ca0000, 0)
	hwnd = u("CreateWindowExW", 0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(utf("Lumen | v1.3.1"))), 0x00ca0000, 0x80000000, 0x80000000, uintptr(r.R-r.L), uintptr(r.B-r.T), 0, 0, inst, 0)
	if hwnd == 0 {
		return
	}
	taskbarCreated = uint32(u("RegisterWindowMessageW", uintptr(unsafe.Pointer(utf("TaskbarCreated")))))
	addTray()
	sysMenu := u("GetSystemMenu", hwnd, 0)
	if sysMenu != 0 {
		u("AppendMenuW", sysMenu, 0x800, 0, 0)
		u("AppendMenuW", sysMenu, 0, menuExit, uintptr(unsafe.Pointer(utf("Exit Lumen (restore lighting)"))))
	}
	u("ShowWindow", hwnd, 5)
	if u("SetTimer", hwnd, 1, 40, 0) == 0 {
		warn("Could not start the lighting timer.")
		u("DestroyWindow", hwnd)
		return
	}
	toggleConnection()
	status = "Detecting supported Vulcan 100..."
	var msg message
	for {
		v := u("GetMessageW", uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if v == 0 || int32(v) == -1 {
			break
		}
		u("TranslateMessage", uintptr(unsafe.Pointer(&msg)))
		u("DispatchMessageW", uintptr(unsafe.Pointer(&msg)))
	}
	syncMinusHook(false)
	for _, f := range fonts {
		g("DeleteObject", f)
	}
}

func writeSettings(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".lumen-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
