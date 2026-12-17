package main

import (
	"syscall"
	"unsafe"
)

// Windows gives this hook no device ID. Reservation affects every keyboard.
var minusHook uintptr
var minusCallback = syscall.NewCallback(minusProc)
var nextHook = user.NewProc("CallNextHookEx")
var reserveMinus bool
var hookToggled bool

type lowKey struct {
	VK, Scan, Flags, Time uint32
	Extra                 uintptr
}

func minusProc(code int32, msg uintptr, k *lowKey) uintptr {
	if code == 0 && k != nil && reserveMinus && active && !pending && !exitRequested {
		if isReservedMinus(k.VK, k.Scan, k.Flags) {
			if msg == 0x100 || msg == 0x104 || msg == 0x101 || msg == 0x105 {
				if minusHold.event(modeScan, msg == 0x101 || msg == 0x105, elapsed()) {
					hookToggled = true
				}
				return 1
			}
		}
	}
	r, _, _ := nextHook.Call(0, uintptr(code), msg, uintptr(unsafe.Pointer(k)))
	return r
}

func syncMinusHook(on bool) {
	if !on || !reserveMinus {
		if minusHook != 0 {
			user.NewProc("UnhookWindowsHookEx").Call(minusHook)
			minusHook = 0
		}
		minusHold = modeHold{}
		hookToggled = false
		return
	}
	if minusHook != 0 {
		return
	}
	inst, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	minusHook, _, _ = user.NewProc("SetWindowsHookExW").Call(13, minusCallback, inst, 0)
}
