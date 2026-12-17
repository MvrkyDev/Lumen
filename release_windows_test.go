package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
	"unsafe"
)

func TestVulcanPath(t *testing.T) {
	for path, want := range map[string]bool{
		"\\\\?\\HID#VID_1E7D&PID_307A&MI_01#123": true,
		"hid#vid_1e7d&pid_307a#123":              true,
		"hid#vid_1e7d&pid_307ab&mi_03":           false,
		"hid#vid_1e7d&pid_307b&mi_01":            false,
		"":                                       false,
	} {
		if vulcanPath(path) != want {
			t.Error(path)
		}
	}
}

func TestSettingsOnly(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	old := dirtyAt
	defer func() { dirtyAt = old; clear(down); clear(ripples); ripples = nil }()
	save()
	before, err := os.ReadFile(configPath())
	if err != nil {
		t.Fatal(err)
	}
	down[30] = true
	for i := 0; i < 100; i++ {
		pulse(keys[i])
	}
	if len(ripples) != 40 {
		t.Fatal(len(ripples))
	}
	save()
	after, err := os.ReadFile(configPath())
	if err != nil || string(before) != string(after) {
		t.Fatal("input changed saved settings", err)
	}
	files, err := os.ReadDir(filepath.Dir(configPath()))
	if err != nil || len(files) != 1 {
		t.Fatal(files, err)
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(after, &fields) != nil || len(fields) != 4 {
		t.Fatal("unexpected settings format")
	}
	for _, name := range []string{"Effect", "Profiles", "DialEffects", "ReserveMinus"} {
		if fields[name] == nil {
			t.Fatal(name)
		}
	}
}

func TestBadSettings(t *testing.T) {
	if _, err := decodeLibrary([]byte("{")); err == nil {
		t.Fatal("accepted broken JSON")
	}
	v, err := decodeLibrary([]byte(`{"Effect":-2,"Profiles":[{"Hue":-15,"Speed":100,"Reaction":50}]}`))
	if err != nil || v.ReserveMinus || v.Effect != 0 || v.Profiles[0].Speed != 3 || v.Profiles[0].Hue != 345 || v.Profiles[0].Reaction != 2.5 {
		t.Fatal(v, err)
	}
}

func TestWindowsStructures(t *testing.T) {
	if unsafe.Sizeof(lowKey{}) != 24 || unsafe.Sizeof(iface{}) != 32 || unsafe.Sizeof(caps{}) != 64 || unsafe.Sizeof(message{}) != 48 || unsafe.Sizeof(rawCollection{}) != 16 {
		t.Fatal("unexpected Windows ABI")
	}
}

func TestSuspendDuringConnect(t *testing.T) {
	defer func() { pending = false; stopAfterConnect = false }()
	pending = true
	suspendLighting()
	if !stopAfterConnect {
		t.Fatal("missed pending connection")
	}
}

func TestDialStop(t *testing.T) {
	f := &fxReader{stop: make(chan struct{}), done: make(chan struct{})}
	directFX = []*fxReader{f}
	go func() { <-f.stop; close(f.done) }()
	stopDirectFX()
	select {
	case <-f.done:
	case <-time.After(time.Second):
		t.Fatal("reader did not stop")
	}
	if len(directFX) != 0 {
		t.Fatal("reader retained")
	}
}

func TestPreviousSettings(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	old := filepath.Join(dir, "Flywheel Lumen", "collection-settings.json")
	if err := os.Mkdir(filepath.Dir(old), 0700); err != nil {
		t.Fatal(err)
	}
	b := []byte(`{"Effect":4,"ReserveMinus":true}`)
	if err := os.WriteFile(old, b, 0600); err != nil {
		t.Fatal(err)
	}
	prev := librarySettings{effect, profiles, dialEffects, reserveMinus}
	before, motion, dirty := cfg, hue, dirtyAt
	defer func() {
		effect, profiles, dialEffects, reserveMinus = prev.Effect, prev.Profiles, prev.DialEffects, prev.ReserveMinus
		cfg, hue, dirtyAt = before, motion, dirty
	}()
	load()
	if effect != 4 || !reserveMinus {
		t.Fatal("previous settings missing")
	}
	reserveMinus = false
	save()
	if configPath() != filepath.Join(dir, "Lumen", "collection-settings.json") {
		t.Fatal("wrong settings folder")
	}
	reserveMinus = true
	load()
	if reserveMinus {
		t.Fatal("new preference ignored")
	}
	if data, err := os.ReadFile(old); err != nil || string(data) != string(b) {
		t.Fatal("old preferences changed")
	}
	if err := os.Remove(configPath()); err != nil {
		t.Fatal(err)
	}
	load()
	if reserveMinus {
		t.Fatal("reset restored old settings")
	}
}
