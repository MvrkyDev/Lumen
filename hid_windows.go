package main

import (
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var hid = systemDLL("hid.dll")
var setup = systemDLL("setupapi.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")

func systemDLL(name string) *syscall.LazyDLL {
	var dir [32768]uint16
	n, _, _ := kernel.NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&dir[0])), uintptr(len(dir)))
	if n == 0 || n >= uintptr(len(dir)) {
		panic("cannot locate Windows system directory")
	}
	return syscall.NewLazyDLL(syscall.UTF16ToString(dir[:n]) + "\\" + name)
}

func utf(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

type guid struct {
	A    uint32
	B, C uint16
	D    [8]byte
}
type iface struct {
	Size     uint32
	G        guid
	Flags    uint32
	Reserved uintptr
}
type caps struct {
	Usage, Page, Input, Output, Feature uint16
	Reserved                            [17]uint16
	Rest                                [10]uint16
}
type device struct {
	ctrl, led    syscall.Handle
	feature      uint16
	originalMode []byte
	fxEndpoints  []fxEndpoint
}

func (d *device) close() {
	if d == nil {
		return
	}
	if d.ctrl != 0 {
		syscall.CloseHandle(d.ctrl)
	}
	if d.led != 0 {
		syscall.CloseHandle(d.led)
	}
}

func openDevice() (*device, error) {
	var g guid
	hid.NewProc("HidD_GetHidGuid").Call(uintptr(unsafe.Pointer(&g)))
	set, _, e := setup.NewProc("SetupDiGetClassDevsW").Call(uintptr(unsafe.Pointer(&g)), 0, 0, 0x12)
	if set == ^uintptr(0) {
		return nil, e
	}
	defer setup.NewProc("SetupDiDestroyDeviceInfoList").Call(set)
	var controls, lights int
	d := &device{}
	fail := func(err error) (*device, error) { d.close(); return nil, err }
	for i := 0; ; i++ {
		if i == 512 {
			return fail(fmt.Errorf("too many HID interfaces"))
		}
		var f iface
		f.Size = uint32(unsafe.Sizeof(f))
		r, _, e := setup.NewProc("SetupDiEnumDeviceInterfaces").Call(set, 0, uintptr(unsafe.Pointer(&g)), uintptr(i), uintptr(unsafe.Pointer(&f)))
		if r == 0 {
			if e != syscall.Errno(259) {
				return fail(fmt.Errorf("HID enumeration: %v", e))
			}
			break
		}
		var needed uint32
		setup.NewProc("SetupDiGetDeviceInterfaceDetailW").Call(set, uintptr(unsafe.Pointer(&f)), 0, 0, uintptr(unsafe.Pointer(&needed)), 0)
		if needed < 8 || needed > 16384 {
			continue
		}
		buf := make([]byte, needed)
		*(*uint32)(unsafe.Pointer(&buf[0])) = 8
		r, _, _ = setup.NewProc("SetupDiGetDeviceInterfaceDetailW").Call(set, uintptr(unsafe.Pointer(&f)), uintptr(unsafe.Pointer(&buf[0])), uintptr(needed), 0, 0)
		if r == 0 {
			continue
		}
		name := syscall.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Pointer(&buf[4])), (len(buf)-4)/2))
		low := strings.ToLower(name)
		if !vulcanPath(low) {
			continue
		}
		ctrl := strings.Contains(low, "&mi_01")
		led := strings.Contains(low, "&mi_03")
		// Zero-access handle exposes capabilities even for protected Windows collections.
		h, err := syscall.CreateFile(utf(name), 0, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, 0, 0)
		if err != nil {
			continue
		}
		var pp uintptr
		r, _, _ = hid.NewProc("HidD_GetPreparsedData").Call(uintptr(h), uintptr(unsafe.Pointer(&pp)))
		if r == 0 {
			syscall.CloseHandle(h)
			continue
		}
		var c caps
		status, _, _ := hid.NewProc("HidP_GetCaps").Call(pp, uintptr(unsafe.Pointer(&c)))
		hid.NewProc("HidD_FreePreparsedData").Call(pp)
		if status != 0x110000 {
			syscall.CloseHandle(h)
			continue
		}
		if c.Input >= 2 && c.Input <= 4096 && c.Page != 0 && !(c.Page == 1 && (c.Usage == 2 || c.Usage == 6)) {
			d.fxEndpoints = append(d.fxEndpoints, fxEndpoint{name, c.Input, c.Page, c.Usage})
		}
		syscall.CloseHandle(h)
		if !(ctrl && c.Page == 0x0b && c.Feature >= 8 && c.Feature <= 4096) && !(led && c.Page == 1 && c.Output == 65) {
			continue
		}
		if ctrl {
			controls++
		} else {
			lights++
		}
		if controls > 1 || lights > 1 {
			return fail(fmt.Errorf("Connect only one Vulcan 100"))
		}
		h, err = syscall.CreateFile(utf(name), syscall.GENERIC_READ|syscall.GENERIC_WRITE, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, 0, 0)
		if err != nil {
			continue
		}
		if ctrl && c.Page == 0x0b && c.Feature >= 8 && c.Feature <= 4096 {

			d.ctrl = h
			d.feature = c.Feature
		} else if led && c.Page == 1 && c.Output == 65 {

			d.led = h
		} else {
			syscall.CloseHandle(h)
		}
	}
	if d.ctrl == 0 || d.led == 0 {
		return fail(fmt.Errorf("Vulcan 100 interfaces unavailable (control=%t, LED=%t). Close Swarm / OpenRGB.", d.ctrl != 0, d.led != 0))
	}
	if err := d.initialize(); err != nil {
		return fail(err)
	}
	return d, nil
}

// Only the start and direct mode reports from the published Vulcan sequence.
// Do not transmit the profile/key mapping reports or firmware data.
func (d *device) setFeature(report []byte) error {
	if len(report) == 0 {
		return fmt.Errorf("empty feature report")
	}
	if len(report) > int(d.feature) {
		return fmt.Errorf("Feature report 0x%02x exceeds device capacity", report[0])
	}
	b := make([]byte, d.feature)
	copy(b, report)
	r, _, e := hid.NewProc("HidD_SetFeature").Call(uintptr(d.ctrl), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	if r == 0 {
		return fmt.Errorf("Feature 0x%02x failed: %v", report[0], e)
	}
	return nil
}

func (d *device) waitReady() error {
	time.Sleep(15 * time.Millisecond)
	for i := 0; i < 20; i++ {
		b := make([]byte, d.feature)
		b[0] = 0x04
		r, _, e := hid.NewProc("HidD_GetFeature").Call(uintptr(d.ctrl), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
		if r == 0 {
			return fmt.Errorf("Read status 0x04 failed: %v", e)
		}
		if b[1] == 1 {
			return nil
		}
		time.Sleep(25 * time.Millisecond)
	}
	return fmt.Errorf("Keyboard did not acknowledge lighting mode (0x04)")
}

// Read the current mode before taking over, when supported by the firmware.
func (d *device) readMode() []byte {
	b := make([]byte, d.feature)
	b[0] = 0x13
	r, _, _ := hid.NewProc("HidD_GetFeature").Call(uintptr(d.ctrl), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	if r == 0 || len(b) < 8 || b[0] != 0x13 || b[1] != 8 {
		return nil
	}
	return append([]byte(nil), b[:8]...)
}

func (d *device) initialize() error {
	d.originalMode = d.readMode()
	if err := d.setFeature([]byte{0x15, 0, 1}); err != nil {
		return err
	}
	if err := d.waitReady(); err != nil {
		return fmt.Errorf("Start handshake: %w", err)
	}
	if err := d.setFeature(modeReport(true)); err != nil {
		return d.rollback(err)
	}
	if err := d.waitReady(); err != nil {
		return d.rollback(fmt.Errorf("Direct mode handshake: %w", err))
	}
	// Clear the previous LED frame once, before starting animation.
	if err := d.send([144]RGB{}); err != nil {
		return d.rollback(fmt.Errorf("Initial LED clear: %w", err))
	}
	return nil
}

// Leave a green frame before release as a visual fallback, then request
// hardware lighting using the same handshake as initial connection.
func (d *device) release() error {
	return restoreLighting(d.send, d.setFeature, d.waitReady, d.originalMode)
}

func (d *device) send(c [144]RGB) error {
	for _, p := range packets(c) {
		var n uint32
		err := syscall.WriteFile(d.led, p[:], &n, nil)
		if err != nil {
			return err
		}
		if n != 65 {
			return fmt.Errorf("Short HID write: %d/65", n)
		}
	}
	return nil
}

func (d *device) rollback(cause error) error {
	if err := d.release(); err != nil {
		return fmt.Errorf("%w | onboard release failed: %v", cause, err)
	}
	return cause
}

func vulcanPath(path string) bool {
	_, rest, found := strings.Cut(strings.ToLower(path), "#vid_1e7d&pid_307a")
	return found && (strings.HasPrefix(rest, "&") || strings.HasPrefix(rest, "#"))
}
