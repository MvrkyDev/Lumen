package main

import "fmt"

type lightingDevice interface {
	send([144]RGB) error
	release() error
	close()
}

type lightingSession struct{ d lightingDevice }

func (s *lightingSession) stop() string {
	if s.d == nil {
		return "STOPPED: USB disconnected"
	}
	d := s.d
	s.d = nil // never allow a frame after releasing control
	err := d.release()
	d.close()
	if err != nil {
		return "STOPPED: onboard release failed: " + err.Error() + " | unplug/replug if needed"
	}
	return "STOPPED: onboard mode requested; green fallback sent"
}

func (s *lightingSession) start(open func() (lightingDevice, error)) string {
	if s.d != nil {
		return "CONNECTED: Vulcan 100 | already connected"
	}
	d, err := open()
	if err != nil {
		return "ERROR: " + err.Error()
	}
	s.d = d
	return "CONNECTED: Vulcan 100 | direct mode acknowledged"
}

func (s *lightingSession) write(c [144]RGB) string {
	if s.d == nil {
		return ""
	}
	if err := s.d.send(c); err != nil {
		return fmt.Sprintf("ERROR: USB lighting write failed: %v | %s", err, s.stop())
	}
	return ""
}

func modeReport(direct bool) []byte {
	b := []byte{0x13, 8, 0, 0, 0, 0, 0, 0}
	if direct {
		b[2] = 1
	}
	return b
}

// Use an exact previous hardware-mode report only when the readback is valid.
func restoreMode(original []byte) []byte {
	if len(original) == 8 && original[0] == 0x13 && original[1] == 8 && original[2] == 0 {
		return append([]byte(nil), original...)
	}
	return modeReport(false)
}

func greenFrame() [144]RGB {
	var c [144]RGB
	for _, k := range keys {
		c[k.LED] = RGB{0, 255, 0}
	}
	return c
}

func restoreLighting(send func([144]RGB) error, feature func([]byte) error, ready func() error, original []byte) error {
	// Even if the final frame fails, still attempt to release control.
	frameErr := send(greenFrame())
	// Some firmware needs the control handshake before a new mode command.
	handshakeErr := feature([]byte{0x15, 0, 1})
	if handshakeErr == nil {
		handshakeErr = ready()
	}
	var modeErr error
	for attempt := 0; attempt < 2; attempt++ {
		modeErr = feature(restoreMode(original))
		if modeErr == nil {
			modeErr = ready()
		}
		if modeErr == nil {
			break
		}
	}
	if modeErr != nil {
		return fmt.Errorf("mode request: %w (handshake: %v, green frame: %v)", modeErr, handshakeErr, frameErr)
	}
	if frameErr != nil {
		return fmt.Errorf("green fallback frame failed: %w; onboard mode requested", frameErr)
	}
	return nil
}
