// Package usb implements USB device enumeration and hardware-level reset for Apple Magic Trackpads.
package usb

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/gousb"
	"github.com/sirupsen/logrus"
)

const (
	// AppleVendorID is Apple Inc.'s USB Vendor ID (1452).
	AppleVendorID gousb.ID = 0x05ac
)

// ErrNoDeviceFound is returned when no matching USB-connected Magic Trackpad is detected.
var ErrNoDeviceFound = errors.New("no USB-connected Apple Magic Trackpad found")

// KnownTrackpadProductIDs maps known Apple Magic Trackpad USB Product IDs to model names.
var KnownTrackpadProductIDs = map[gousb.ID]string{
	0x0324: "Magic Trackpad (USB-C)",
	0x0265: "Magic Trackpad 2 (Lightning)",
}

// Options controls which USB devices are matched for reset.
type Options struct {
	ProductID    gousb.ID
	HasProductID bool
}

// MatchDevice reports whether a USB device with the given vendor/product IDs matches opts.
func MatchDevice(vendor, product gousb.ID, opts Options) bool {
	if vendor != AppleVendorID {
		return false
	}
	if opts.HasProductID {
		return product == opts.ProductID
	}
	_, ok := KnownTrackpadProductIDs[product]
	return ok
}

// HasMatchingDevice reports whether at least one matching Apple Magic Trackpad is connected via USB.
// Devices are only inspected, not opened.
func HasMatchingDevice(opts Options) (bool, error) {
	ctx := gousb.NewContext()
	defer closeContext(ctx)

	found := false
	_, err := ctx.OpenDevices(func(desc *gousb.DeviceDesc) bool {
		if MatchDevice(desc.Vendor, desc.Product, opts) {
			found = true
		}
		return false
	})
	if err != nil {
		return false, fmt.Errorf("failed to enumerate USB devices: %w", err)
	}
	return found, nil
}

// Reset sends a hardware-level USB reset signal to all matching Apple Magic Trackpad devices.
func Reset(opts Options) error {
	ctx := gousb.NewContext()
	defer closeContext(ctx)

	logrus.Debug("Scanning for USB-connected Apple Magic Trackpad...")

	devs, err := ctx.OpenDevices(func(desc *gousb.DeviceDesc) bool {
		return MatchDevice(desc.Vendor, desc.Product, opts)
	})
	// Always close any partially opened handles, even when OpenDevices returns an error.
	defer closeDevices(devs)

	if err != nil {
		return fmt.Errorf("failed to open USB device: %w", err)
	}

	if len(devs) == 0 {
		return ErrNoDeviceFound
	}

	var failed int
	debugEnabled := logrus.IsLevelEnabled(logrus.DebugLevel)

	for _, d := range devs {
		if debugEnabled {
			if b, marshalErr := json.MarshalIndent(d.Desc, "", "  "); marshalErr == nil {
				logrus.Debugf("Matched USB device %s descriptor:\n%s", d.String(), string(b))
			}
		}

		id := fmt.Sprintf("%s:%s", d.Desc.Vendor, d.Desc.Product)
		logrus.Debugf("Matched USB device: %s", d.String())
		logrus.Infof("Resetting USB trackpad (%s)...", id)
		if err := d.Reset(); err != nil {
			failed++
			logrus.Errorf("Failed to reset USB trackpad (%s): %v", id, err)
		} else {
			logrus.Info("USB trackpad reset done")
		}
	}

	if failed > 0 {
		return fmt.Errorf("failed to reset %d of %d USB device(s)", failed, len(devs))
	}

	return nil
}

// ListAppleDevices enumerates and logs all connected Apple USB devices without opening them.
func ListAppleDevices() error {
	ctx := gousb.NewContext()
	defer closeContext(ctx)

	logrus.Debug("Listing connected Apple USB devices...")

	var count int
	_, err := ctx.OpenDevices(func(desc *gousb.DeviceDesc) bool {
		if desc.Vendor == AppleVendorID {
			count++
			if model, ok := KnownTrackpadProductIDs[desc.Product]; ok {
				logrus.Infof("USB: %s:%s (%s)", desc.Vendor, desc.Product, model)
			} else {
				logrus.Infof("USB: %s:%s", desc.Vendor, desc.Product)
			}
		}
		// Return false so devices are only inspected, not opened.
		return false
	})
	if err != nil {
		return fmt.Errorf("failed to enumerate USB devices: %w", err)
	}

	if count == 0 {
		logrus.Info("No Apple USB devices found")
	}

	return nil
}

func closeContext(ctx *gousb.Context) {
	if err := ctx.Close(); err != nil {
		logrus.Debugf("Failed to close libusb context: %v", err)
	}
}

func closeDevices(devs []*gousb.Device) {
	for _, d := range devs {
		if err := d.Close(); err != nil {
			logrus.Debugf("Failed to close USB device handle (%s): %v", d.String(), err)
		}
	}
}
