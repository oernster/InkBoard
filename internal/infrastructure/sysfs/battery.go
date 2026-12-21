// Package sysfs reads the tablet's battery state from the kernel's
// power-supply files (paths measured on a Paper Pro, firmware 3.29.1.0).
package sysfs

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"remarkablepro-display/internal/domain"
)

// Default locations under PowerSupplyRoot.
const (
	PowerSupplyRoot = "/sys/class/power_supply"
	gaugeCapacity   = "max1726x_battery/capacity"
	chargerOnline   = "max77963-charger/online"
	maxPercent      = 100
)

// Battery implements the application's BatteryReader.
type Battery struct{ root string }

// NewBattery reads from the given power-supply directory.
func NewBattery(root string) Battery { return Battery{root: root} }

// Battery reads the charge; a missing charger file means not charging.
func (b Battery) Battery() (domain.Battery, error) {
	raw, err := os.ReadFile(filepath.Join(b.root, gaugeCapacity))
	if err != nil {
		return domain.Battery{}, err
	}
	pct, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil || pct < 0 || pct > maxPercent {
		return domain.Battery{}, fmt.Errorf("battery capacity %q is not a percentage", strings.TrimSpace(string(raw)))
	}
	online, err := os.ReadFile(filepath.Join(b.root, chargerOnline))
	charging := err == nil && strings.TrimSpace(string(online)) == "1"
	return domain.Battery{Percent: pct, Charging: charging}, nil
}
