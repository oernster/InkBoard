package sysfs

import (
	"os"
	"path/filepath"
	"testing"
)

func plant(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBatteryReadsChargeAndCharger(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	plant(t, root, gaugeCapacity, "97\n")
	plant(t, root, chargerOnline, "1\n")
	b, err := NewBattery(root).Battery()
	if err != nil || b.Percent != 97 || !b.Charging {
		t.Errorf("battery %+v err %v", b, err)
	}
}

func TestBatteryWithoutChargerFileIsNotCharging(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	plant(t, root, gaugeCapacity, "40")
	b, err := NewBattery(root).Battery()
	if err != nil || b.Percent != 40 || b.Charging {
		t.Errorf("battery %+v err %v", b, err)
	}
}

func TestBatteryFailures(t *testing.T) {
	t.Parallel()
	if _, err := NewBattery(t.TempDir()).Battery(); err == nil {
		t.Error("missing gauge must be an error")
	}
	for _, bad := range []string{"abc", "-1", "101"} {
		root := t.TempDir()
		plant(t, root, gaugeCapacity, bad)
		if _, err := NewBattery(root).Battery(); err == nil {
			t.Errorf("capacity %q accepted", bad)
		}
	}
}
