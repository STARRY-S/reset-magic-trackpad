// Package cmd implements CLI flag parsing and mode routing for reset-magic-trackpad.
package cmd

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/STARRY-S/reset-magic-trackpad/pkg/bluetooth"
	"github.com/STARRY-S/reset-magic-trackpad/pkg/usb"
	"github.com/STARRY-S/reset-magic-trackpad/pkg/util"
	"github.com/google/gousb"
	"github.com/sirupsen/logrus"
)

const (
	modeAuto      = "auto"
	modeUSB       = "usb"
	modeBluetooth = "bluetooth"
	modeAll       = "all"
)

type options struct {
	mode           string
	listAll        bool
	debug          bool
	pid            gousb.ID
	hasPID         bool
	mac            string
	reconnectDelay time.Duration
	connectTimeout time.Duration
}

// Execute parses CLI flags, runs the requested operation, and returns an exit code.
func Execute(args []string) int {
	opts, err := parseFlags(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 2
	}

	util.InitLogger(opts.debug)
	if opts.debug {
		logrus.Debug("Debug logging enabled")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, opts); err != nil {
		logrus.Errorf("Operation failed: %v", err)
		return 1
	}

	return 0
}

func parseFlags(args []string) (options, error) {
	var opts options
	var pidStr string

	fs := flag.NewFlagSet("reset-magic-trackpad", flag.ContinueOnError)
	fs.StringVar(&opts.mode, "mode", modeAll, "Reset mode: all (alias: full; default), auto, usb, or bluetooth (alias: bt)")
	fs.BoolVar(&opts.listAll, "list", false, "List detected Apple USB and/or Bluetooth trackpad devices without resetting")
	fs.BoolVar(&opts.debug, "debug", os.Getenv("DEBUG") != "", "Enable debug logging (also enabled when DEBUG env var is set)")
	fs.StringVar(&pidStr, "pid", "", "Override USB Product ID in hex or decimal (e.g. 0x0324)")
	fs.StringVar(&opts.mac, "mac", "", "Override Bluetooth MAC address (falls back to TRACKPAD_MAC env var or auto-detection)")
	fs.DurationVar(&opts.reconnectDelay, "delay", bluetooth.DefaultReconnectDelay, "Wait duration between Bluetooth disconnect and reconnect")
	fs.DurationVar(&opts.connectTimeout, "timeout", bluetooth.DefaultConnectTimeout, "Timeout waiting for Bluetooth trackpad reconnection")

	if err := fs.Parse(args); err != nil {
		return opts, err
	}

	if opts.mac == "" {
		opts.mac = os.Getenv("TRACKPAD_MAC")
	}

	mode, err := normalizeMode(opts.mode)
	if err != nil {
		return opts, err
	}
	opts.mode = mode

	if pidStr != "" {
		v, err := util.ParseUint16(pidStr)
		if err != nil {
			return opts, fmt.Errorf("invalid -pid value: %w", err)
		}
		opts.pid = gousb.ID(v)
		opts.hasPID = true
	}

	return opts, nil
}

func normalizeMode(raw string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", modeAll, "full":
		return modeAll, nil
	case modeAuto:
		return modeAuto, nil
	case modeUSB:
		return modeUSB, nil
	case modeBluetooth, "bt":
		return modeBluetooth, nil
	default:
		return "", fmt.Errorf("invalid -mode value %q (expected all, auto, usb, or bluetooth)", raw)
	}
}

func run(ctx context.Context, opts options) error {
	if opts.listAll {
		return runList(ctx, opts)
	}

	usbOpts := usb.Options{
		ProductID:    opts.pid,
		HasProductID: opts.hasPID,
	}
	btOpts := bluetooth.Options{
		MAC:            opts.mac,
		ReconnectDelay: opts.reconnectDelay,
		ConnectTimeout: opts.connectTimeout,
	}

	switch opts.mode {
	case modeUSB:
		err := usb.Reset(usbOpts)
		if errors.Is(err, usb.ErrNoDeviceFound) {
			return fmt.Errorf("%w; check the cable connection or run with -list", err)
		}
		return err

	case modeBluetooth:
		return bluetooth.Reset(ctx, btOpts)

	case modeAuto:
		err := usb.Reset(usbOpts)
		if err == nil {
			return nil
		}
		if !errors.Is(err, usb.ErrNoDeviceFound) {
			return err
		}

		logrus.Info("No USB trackpad found, falling back to Bluetooth")
		if btErr := bluetooth.Reset(ctx, btOpts); btErr != nil {
			return fmt.Errorf("USB trackpad not found and Bluetooth reset failed: %w", btErr)
		}
		return nil

	case modeAll:
		return runFullReset(ctx, usbOpts, btOpts)

	default:
		return fmt.Errorf("unsupported mode: %s", opts.mode)
	}
}

func runFullReset(ctx context.Context, usbOpts usb.Options, btOpts bluetooth.Options) error {
	var errs []error
	usbResetDone := false

	if err := usb.Reset(usbOpts); err != nil {
		if errors.Is(err, usb.ErrNoDeviceFound) {
			logrus.Info("No USB trackpad found")
		} else {
			errs = append(errs, fmt.Errorf("USB reset: %w", err))
		}
	} else {
		usbResetDone = true
	}

	// When USB reset already succeeded, avoid hanging on Bluetooth connect if the trackpad
	// is currently in wired USB mode (not connected over Bluetooth).
	btOpts.SkipIfDisconnected = usbResetDone
	if err := bluetooth.Reset(ctx, btOpts); err != nil {
		if usbResetDone && (errors.Is(err, bluetooth.ErrBlueutilNotFound) || errors.Is(err, bluetooth.ErrNoDeviceFound)) {
			logrus.Warnf("Skipping Bluetooth reset: %v", err)
		} else {
			errs = append(errs, fmt.Errorf("bluetooth reset: %w", err))
		}
	}

	return errors.Join(errs...)
}

func runList(ctx context.Context, opts options) error {
	switch opts.mode {
	case modeUSB:
		return usb.ListAppleDevices()
	case modeBluetooth:
		return bluetooth.ListDevices(ctx)
	case modeAuto, modeAll:
		if err := usb.ListAppleDevices(); err != nil {
			return err
		}
		if err := bluetooth.ListDevices(ctx); err != nil {
			if errors.Is(err, bluetooth.ErrBlueutilNotFound) {
				logrus.Warnf("Skipping Bluetooth device listing: %v", err)
				return nil
			}
			return err
		}
		return nil
	default:
		return fmt.Errorf("unsupported mode: %s", opts.mode)
	}
}
