package main

import (
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

const trayMessage = 0x8001
const trayHideMessage = 0x8002
const menuOpen = 1001
const menuConnect = 1002
const menuExit = 0x1f00

var shell = systemDLL("shell32.dll")
var trayAdded bool
var trayError string
var trayIcon uintptr
var taskbarCreated uint32
var exitRequested, exitStopSent bool
var exitWarning string

// NOTIFYICONDATAW, Unicode full structure for Windows x64.
type notifyIconData struct {
	Size                uint32
	Window              uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	Timeout             uint32
	InfoTitle           [64]uint16
	InfoFlags           uint32
	GUID                guid
	BalloonIcon         uintptr
}

// Compile-time check for Windows x64 ABI.
var _ [976 - unsafe.Sizeof(notifyIconData{})]byte
var _ [unsafe.Sizeof(notifyIconData{}) - 976]byte

func trayData() notifyIconData {
	n := notifyIconData{Window: hwnd, ID: 1}
	n.Size = uint32(unsafe.Sizeof(n))
	return n
}

func notify(action uintptr, n *notifyIconData) (bool, error) {
	r, _, err := shell.NewProc("Shell_NotifyIconW").Call(action, uintptr(unsafe.Pointer(n)))
	runtime.KeepAlive(n)
	return r != 0, err
}

func addTray() bool {
	if trayAdded {
		return true
	}
	n := trayData()
	n.Flags = 7
	n.Callback = trayMessage
	if trayIcon == 0 {
		trayIcon = u("LoadIconW", 0, 32512)
		if trayIcon == 0 {
			trayIcon = u("LoadImageW", 0, 32512, 1, 16, 16, 0x8000)
		}
	}
	if trayIcon == 0 {
		trayError = "Could not load tray icon"
		return false
	}
	n.Icon = trayIcon
	tip, _ := syscall.UTF16FromString("Flywheel Lumen")
	copy(n.Tip[:], tip)
	for _, sz := range []uint32{976, 968, 952} {
		n.Size = sz
		ok, err := notify(0, &n)
		if ok {
			trayAdded = true
			trayError = ""
			// Use version 4 notifications when supported; older shell callback is also handled.
			n.Timeout = 4
			notify(4, &n)
			return true
		}
		trayError = fmt.Sprintf("Shell_NotifyIcon failed (size %d): %v", sz, err)
	}
	return false
}

func removeTray() {
	if !trayAdded {
		return
	}
	n := trayData()
	notify(2, &n)
	trayAdded = false
}

func restoreWindow() {
	u("ShowWindow", hwnd, 5)
	u("ShowWindow", hwnd, 9)
	u("SetForegroundWindow", hwnd)
	u("InvalidateRect", hwnd, 0, 0)
}

func hideWindow() {
	if exitRequested {
		return
	}
	if !addTray() {
		if u("IsIconic", hwnd) != 0 {
			restoreWindow()
		}
		warn("Cannot hide to the notification area. Window left open. " + trayError)
		return
	}
	u("ShowWindow", hwnd, 0)
}

func trayMenu() {
	if exitRequested {
		return
	}
	menu := u("CreatePopupMenu")
	if menu == 0 {
		return
	}
	defer u("DestroyMenu", menu)
	u("AppendMenuW", menu, 0, menuOpen, uintptr(unsafe.Pointer(utf("Open Lumen"))))
	label := "Connect USB"
	if active {
		label = "Disconnect / restore lighting"
	}
	flags := uintptr(0)
	if pending {
		flags = 3
	}
	u("AppendMenuW", menu, flags, menuConnect, uintptr(unsafe.Pointer(utf(label))))
	u("AppendMenuW", menu, 0x800, 0, 0)
	for i, n := range effectNames {
		flags := uintptr(0)
		if i == effect {
			flags = 8
		}
		u("AppendMenuW", menu, flags, uintptr(1100+i), uintptr(unsafe.Pointer(utf(n))))
	}
	u("AppendMenuW", menu, 0, 1110, uintptr(unsafe.Pointer(utf(map[bool]string{true: "Dial controls colours", false: "Dial selects effects"}[dialEffects]))))
	u("AppendMenuW", menu, 0x800, 0, 0)
	u("AppendMenuW", menu, 0, menuExit, uintptr(unsafe.Pointer(utf("Exit Lumen"))))
	var pt point
	u("GetCursorPos", uintptr(unsafe.Pointer(&pt)))
	u("SetForegroundWindow", hwnd)
	cmd := u("TrackPopupMenu", menu, 0x182, uintptr(pt.X), uintptr(pt.Y), 0, hwnd, 0)
	u("PostMessageW", hwnd, 0, 0, 0)
	if cmd >= 1100 && cmd < uintptr(1100+effectCount) {
		changeEffect(int(cmd - 1100))
		return
	}
	if cmd == 1110 {
		toggleDialMode()
		return
	}
	switch cmd {
	case menuOpen:
		restoreWindow()
	case menuConnect:
		toggleConnection()
	case menuExit:
		requestExit()
	}
}

func warn(s string) {
	u("MessageBoxW", hwnd, uintptr(unsafe.Pointer(utf(s))), uintptr(unsafe.Pointer(utf("Flywheel Lumen"))), 0x10030)
}

func toggleConnection() {
	if pending || exitRequested {
		return
	}
	if active {
		raw(false)
	}
	pending = true
	status = "Opening or releasing USB lighting..."
	commands <- !active
}

func requestExit() {
	if exitRequested {
		return
	}
	if dirtyAt >= 0 {
		save()
	}
	exitRequested = true
	if strings.Contains(status, "release failed") {
		exitWarning = status
	}
	raw(false)
	status = "Exiting: waiting for USB lighting release..."
	continueExit()
}

func continueExit() {
	if pending || exitStopSent {
		return
	}
	exitStopSent = true
	pending = true
	commands <- false
}
