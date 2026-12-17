package main

import (
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type fxEndpoint struct {
	path        string
	length      uint16
	page, usage uint16
}

var endpoints = make(chan []fxEndpoint, 1)
var connectedFX []fxEndpoint

type fxInputEvent struct {
	data [5]byte
	err  error
}
type fxReader struct {
	ep     fxEndpoint
	stop   chan struct{}
	done   chan struct{}
	events chan fxInputEvent
}

var directFX []*fxReader
var lastDialAt time.Time
var lastDialSource string
var lastDialBytes [5]byte
var decoder dialDecoder

func startDirectFX(ep fxEndpoint) (*fxReader, error) {
	if ep.path == "" || ep.length < 2 || ep.length > 4096 {
		return nil, fmt.Errorf("control input unavailable (%d bytes)", ep.length)
	}
	h, e := syscall.CreateFile(utf(ep.path), syscall.GENERIC_READ, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_OVERLAPPED, 0)
	if e != nil {
		return nil, e
	}
	event, _, e := kernel.NewProc("CreateEventW").Call(0, 1, 0, 0)
	if event == 0 {
		syscall.CloseHandle(h)
		return nil, e
	}
	f := &fxReader{ep, make(chan struct{}), make(chan struct{}), make(chan fxInputEvent, 256)}
	go f.run(h, syscall.Handle(event), int(ep.length))
	return f, nil
}

func (f *fxReader) run(h, event syscall.Handle, length int) {
	defer close(f.done)
	defer syscall.CloseHandle(h)
	defer syscall.CloseHandle(event)
	buf := make([]byte, length)
	ov := new(syscall.Overlapped)
	n := new(uint32)
	var pin runtime.Pinner
	pin.Pin(&buf[0])
	pin.Pin(ov)
	pin.Pin(n)
	defer pin.Unpin()
	get := kernel.NewProc("GetOverlappedResult")
	reset := kernel.NewProc("ResetEvent")
	fail := func(e error) {
		select {
		case f.events <- fxInputEvent{err: e}:
		case <-f.stop:
		}
	}
	for {
		select {
		case <-f.stop:
			return
		default:
		}
		reset.Call(uintptr(event))
		*ov = syscall.Overlapped{HEvent: event}
		*n = 0
		e := syscall.ReadFile(h, buf, n, ov)
		if e == syscall.ERROR_IO_PENDING {
			for {
				select {
				case <-f.stop:
					_ = syscall.CancelIoEx(h, ov)
					get.Call(uintptr(h), uintptr(unsafe.Pointer(ov)), uintptr(unsafe.Pointer(n)), 1)
					return
				default:
				}
				state, err := syscall.WaitForSingleObject(event, 75)
				if state == 258 {
					continue
				}
				if state != 0 || err != nil {
					_ = syscall.CancelIoEx(h, ov)
					get.Call(uintptr(h), uintptr(unsafe.Pointer(ov)), uintptr(unsafe.Pointer(n)), 1)
					fail(fmt.Errorf("FX wait: %v (%d)", err, state))
					return
				}
				r, _, er := get.Call(uintptr(h), uintptr(unsafe.Pointer(ov)), uintptr(unsafe.Pointer(n)), 0)
				if r == 0 {
					fail(er)
					return
				}
				break
			}
		} else if e != nil {
			fail(e)
			return
		}
		if *n == 0 {
			fail(fmt.Errorf("empty FX read"))
			return
		}
		size := int(*n)
		if size > len(buf) {
			size = len(buf)
		}
		ev := fxInputEvent{}
		valid := isDialReport(buf[:size])
		if valid {
			copy(ev.data[:], buf[:5])
		}
		clear(buf)
		if !valid {
			continue
		}
		select {
		case f.events <- ev:
		case <-f.stop:
			return
		}
	}
}

func stopDirectFX() {
	for _, f := range directFX {
		close(f.stop)
	}
	deadline := time.NewTimer(200 * time.Millisecond)
	defer deadline.Stop()
	readers := directFX
	directFX = nil
	for _, f := range readers {
		select {
		case <-f.done:
		case <-deadline.C:
			status = "Dial reader still closing"
			return
		}
	}
}

func endpointLabel(ep fxEndpoint) string {
	low := strings.ToLower(ep.path)
	mi := "?"
	if i := strings.Index(low, "&mi_"); i >= 0 && len(low) >= i+6 {
		mi = low[i+4 : i+6]
	}
	return fmt.Sprintf("MI%s %04X/%04X", mi, ep.page, ep.usage)
}

func applyFX(b []byte, source string) {
	if !active || pending || exitRequested {
		return
	}
	if !isDialReport(b) {
		return
	}
	var sig [5]byte
	copy(sig[:], b)
	n := time.Now()
	if source != lastDialSource && sig == lastDialBytes && n.Sub(lastDialAt) < 30*time.Millisecond {
		return
	}
	lastDialSource = source
	lastDialBytes = sig
	lastDialAt = n
	d := decoder.event(b)
	if d != 0 {
		if dialEffects {
			changeEffect(effect + d)
		} else {
			shiftHue(d)
		}
	}
}

func drainFX() {
	for i := 0; i < len(directFX); {
		f := directFX[i]
		failed := false
		for j := 0; j < 256; j++ {
			select {
			case ev := <-f.events:
				if ev.err != nil {
					status = "Dial read failed: " + ev.err.Error()
					failed = true
					break
				}
				applyFX(ev.data[:], "HID "+endpointLabel(f.ep))
			default:
				j = 256
			}
			if failed {
				break
			}
		}
		if failed {
			close(f.stop)
			<-f.done
			directFX = append(directFX[:i], directFX[i+1:]...)
			continue
		}
		i++
	}
}
