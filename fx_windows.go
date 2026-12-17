package main

import (
	"syscall"
	"unsafe"
)

type rawCollection struct {
	Page, Usage uint16
	Flags       uint32
	Target      uintptr
}
type rawListEntry struct {
	Handle uintptr
	Kind   uint32
}

func rawName(h uintptr) string {
	var n uint32
	if u("GetRawInputDeviceInfoW", h, 0x20000007, 0, uintptr(unsafe.Pointer(&n))) == 0xffffffff || n == 0 || n > 4096 {
		return ""
	}
	b := make([]uint16, n+1)
	r := u("GetRawInputDeviceInfoW", h, 0x20000007, uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&n)))
	if uint32(r) == 0xffffffff {
		return ""
	}
	return syscall.UTF16ToString(b)
}

func isFXDevice(h uintptr) bool {
	n := rawName(h)
	return vulcanPath(n)
}

func registerFX(on bool) {
	if !on {
		stopDirectFX()
		registerRawFX(false)
		return
	}
	if fxRegistered || len(directFX) > 0 {
		return
	}
	for _, ep := range connectedFX {
		f, e := startDirectFX(ep)
		if e != nil {
			continue
		}
		directFX = append(directFX, f)
	}
	registerRawFX(true)
}

func registerRawFX(on bool) {
	for _, c := range fxCollections {
		c.Flags = 1
		c.Target = 0
		u("RegisterRawInputDevices", uintptr(unsafe.Pointer(&c)), 1, unsafe.Sizeof(c))
	}
	fxCollections = nil
	fxRegistered = false
	if !on {
		return
	}
	var n uint32
	size := unsafe.Sizeof(rawListEntry{})
	if uint32(u("GetRawInputDeviceList", 0, uintptr(unsafe.Pointer(&n)), size)) == 0xffffffff || n == 0 || n > 1024 {
		return
	}
	list := make([]rawListEntry, n)
	r := u("GetRawInputDeviceList", uintptr(unsafe.Pointer(&list[0])), uintptr(unsafe.Pointer(&n)), size)
	if uint32(r) == 0xffffffff || r > uintptr(len(list)) {
		return
	}
	for _, d := range list[:int(r)] {
		if d.Kind != 2 || !isFXDevice(d.Handle) {
			continue
		}
		// RID_DEVICE_INFO is 32 bytes; HID usage page and usage follow three DWORDs.
		var info [32]byte
		*(*uint32)(unsafe.Pointer(&info[0])) = 32
		sz := uint32(len(info))
		if uint32(u("GetRawInputDeviceInfoW", d.Handle, 0x2000000b, uintptr(unsafe.Pointer(&info[0])), uintptr(unsafe.Pointer(&sz)))) == 0xffffffff {
			continue
		}
		page := *(*uint16)(unsafe.Pointer(&info[20]))
		usage := *(*uint16)(unsafe.Pointer(&info[22]))
		if page == 0 || usage == 0 || (page == 1 && (usage == 2 || usage == 6)) {
			continue
		}
		c := rawCollection{page, usage, 0x100, hwnd}
		duplicate := false
		for _, v := range fxCollections {
			if v.Page == page && v.Usage == usage {
				duplicate = true
			}
		}
		if !duplicate && u("RegisterRawInputDevices", uintptr(unsafe.Pointer(&c)), 1, unsafe.Sizeof(c)) != 0 {
			fxCollections = append(fxCollections, c)
			fxRegistered = true
		}
	}
}

func handleFX(b []byte) {
	if len(b) < 32 {
		return
	}
	h := *(*uintptr)(unsafe.Pointer(&b[8]))
	if !isFXDevice(h) {
		return
	}
	size := int(*(*uint32)(unsafe.Pointer(&b[24])))
	count := int(*(*uint32)(unsafe.Pointer(&b[28])))
	if size < 1 || count < 1 || count > (len(b)-32)/size {
		return
	}
	for i := 0; i < count; i++ {
		applyFX(b[32+i*size:32+(i+1)*size], "Raw")
	}
}
