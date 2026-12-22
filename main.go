package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strconv"

	"github.com/google/gousb"
)

const (
	appleVendorID gousb.ID = 0x05ac // Apple Inc. USB Vendor ID (1452)
)

// knownTrackpadProductIDs lists USB Product IDs for Apple Magic Trackpad models.
var knownTrackpadProductIDs = map[gousb.ID]string{
	0x0324: "Magic Trackpad (USB-C)",
	0x0265: "Magic Trackpad 2 (Lightning)",
}

type options struct {
	debug   bool
	listAll bool
	pid     gousb.ID
	hasPID  bool
}

func main() {
	opts, err := parseFlags()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(2)
	}

	level := slog.LevelInfo
	if opts.debug {
		level = slog.LevelDebug
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(logger)

	if opts.debug {
		slog.Debug("Debug logging enabled")
	}

	if err := run(opts); err != nil {
		slog.Error("Operation failed", "error", err)
		os.Exit(1)
	}
}

func parseFlags() (options, error) {
	var opts options
	var pidStr string

	flag.BoolVar(&opts.debug, "debug", os.Getenv("DEBUG") != "", "Enable debug logging (also enabled when DEBUG env var is set)")
	flag.BoolVar(&opts.listAll, "list", false, "List all connected Apple USB devices without resetting")
	flag.StringVar(&pidStr, "pid", "", "Override USB Product ID in hex or decimal (e.g. 0x0324)")
	flag.Parse()

	if pidStr != "" {
		v, err := strconv.ParseUint(pidStr, 0, 16)
		if err != nil {
			return opts, fmt.Errorf("invalid -pid value %q: %w", pidStr, err)
		}
		opts.pid = gousb.ID(v)
		opts.hasPID = true
	}

	return opts, nil
}

func run(opts options) error {
	// Initialize libusb context.
	ctx := gousb.NewContext()
	defer ctx.Close()

	if opts.listAll {
		return listAppleDevices(ctx)
	}

	slog.Info("Scanning for USB-connected Apple Magic Trackpad...")

	// Open matching Apple Magic Trackpad devices.
	devs, err := ctx.OpenDevices(func(desc *gousb.DeviceDesc) bool {
		if desc.Vendor != appleVendorID {
			return false
		}
		if opts.hasPID {
			return desc.Product == opts.pid
		}
		_, ok := knownTrackpadProductIDs[desc.Product]
		return ok
	})
	// Always close any partially opened handles, even if OpenDevices returned an error.
	defer closeDevices(devs)

	if err != nil {
		return fmt.Errorf("failed to open USB device: %w", err)
	}

	if len(devs) == 0 {
		return errors.New("no USB-connected Apple Magic Trackpad found; check the cable connection or run with -list to inspect Apple USB devices")
	}

	// Send a hardware-level USB reset to each matched device.
	var failed int
	debugEnabled := slog.Default().Enabled(context.Background(), slog.LevelDebug)

	for _, d := range devs {
		if debugEnabled {
			if b, marshalErr := json.MarshalIndent(d.Desc, "", "  "); marshalErr == nil {
				slog.Debug("Matched USB device descriptor", "device", d.String(), "descriptor", string(b))
			}
		}

		slog.Info("Found trackpad, sending hardware USB reset...", "device", d.String())
		if err := d.Reset(); err != nil {
			failed++
			slog.Error("Failed to reset device", "device", d.String(), "error", err)
		} else {
			slog.Info("Device reset succeeded; it should reconnect automatically", "device", d.String())
		}
	}

	if failed > 0 {
		return fmt.Errorf("failed to reset %d of %d device(s)", failed, len(devs))
	}

	return nil
}

func listAppleDevices(ctx *gousb.Context) error {
	slog.Info("Listing connected Apple USB devices...")

	var count int
	_, err := ctx.OpenDevices(func(desc *gousb.DeviceDesc) bool {
		if desc.Vendor == appleVendorID {
			count++
			model := knownTrackpadProductIDs[desc.Product]
			if model == "" {
				model = "unknown"
			}
			slog.Info("Found Apple USB device",
				"device", desc.String(),
				"vid", desc.Vendor.String(),
				"pid", desc.Product.String(),
				"known_trackpad", model,
			)
		}
		// Return false so devices are only inspected, not opened.
		return false
	})
	if err != nil {
		return fmt.Errorf("failed to enumerate USB devices: %w", err)
	}

	if count == 0 {
		slog.Info("No Apple USB devices found")
	}
	return nil
}

func closeDevices(devs []*gousb.Device) {
	for _, d := range devs {
		if err := d.Close(); err != nil {
			slog.Debug("Failed to close USB device handle", "device", d.String(), "error", err)
		}
	}
}
