package main

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"
)

type fakeDevice struct {
	calls                []string
	releaseErr, writeErr error
}

func (d *fakeDevice) send([144]RGB) error { d.calls = append(d.calls, "write"); return d.writeErr }
func (d *fakeDevice) release() error      { d.calls = append(d.calls, "release"); return d.releaseErr }
func (d *fakeDevice) close()              { d.calls = append(d.calls, "close") }
func TestModeReport(t *testing.T) {
	if !bytes.Equal(modeReport(true), []byte{0x13, 8, 1, 0, 0, 0, 0, 0}) || !bytes.Equal(modeReport(false), []byte{0x13, 8, 0, 0, 0, 0, 0, 0}) {
		t.Fatal("wrong mode report")
	}
}

func TestReleaseLifecycle(t *testing.T) {
	for _, failure := range []bool{false, true} {
		var s lightingSession
		d := &fakeDevice{}
		if failure {
			d.releaseErr = errors.New("test failure")
		}
		s.start(func() (lightingDevice, error) { return d, nil })
		s.write([144]RGB{})
		result := s.stop()
		s.write([144]RGB{})
		s.stop()
		if !reflect.DeepEqual(d.calls, []string{"write", "release", "close"}) {
			t.Fatal(d.calls)
		}
		if strings.Contains(result, "failed") != failure {
			t.Fatal(result)
		}
	}
}

func TestWriteFailureReleases(t *testing.T) {
	var s lightingSession
	d := &fakeDevice{writeErr: errors.New("test write failure")}
	s.start(func() (lightingDevice, error) { return d, nil })
	if !strings.HasPrefix(s.write([144]RGB{}), "ERROR") {
		t.Fatal("error missing")
	}
	if !reflect.DeepEqual(d.calls, []string{"write", "release", "close"}) || s.d != nil {
		t.Fatal(d.calls)
	}
}

func TestRestoreLighting(t *testing.T) {
	var calls []string
	original := []byte{0x13, 8, 0, 0, 0, 0, 0, 0}
	err := restoreLighting(func(c [144]RGB) error {
		calls = append(calls, "green")
		for _, k := range keys {
			if c[k.LED] != (RGB{0, 255, 0}) {
				t.Fatal("missing green key")
			}
		}
		return nil
	}, func(b []byte) error {
		if b[0] == 0x15 {
			calls = append(calls, "handshake")
		} else {
			calls = append(calls, "mode")
			if !bytes.Equal(b, original) {
				t.Fatal(b)
			}
		}
		return nil
	}, func() error { calls = append(calls, "ready"); return nil }, original)
	if err != nil || !reflect.DeepEqual(calls, []string{"green", "handshake", "ready", "mode", "ready"}) {
		t.Fatal(calls, err)
	}
}

func TestRestoreLightingRetry(t *testing.T) {
	count := 0
	err := restoreLighting(func([144]RGB) error { return errors.New("frame failure") }, func(b []byte) error {
		if b[0] == 0x13 {
			count++
			if count == 1 {
				return errors.New("retry")
			}
		}
		return nil
	}, func() error { return nil }, nil)
	if count != 2 || err == nil {
		t.Fatal(count, err)
	}
	if !bytes.Equal(restoreMode([]byte{0x13, 8, 1, 0, 0, 0, 0, 0}), modeReport(false)) {
		t.Fatal("direct mode must not restore")
	}
}
