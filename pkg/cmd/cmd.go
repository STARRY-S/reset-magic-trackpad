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
	"github.com/STARRY-S/reset-magic-trackpad/pkg/version"
	"github.com/google/gousb"
	"github.com/sirupsen/logrus"
)

const (
	modeAuto      = "auto"
	modeUSB       = "usb"
	modeBluetooth = "bluetooth"
	modeAll       = "all"

	defaultIdleTimeout = 10 * time.Minute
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
	waitIdle       time.Duration
	idleTimeout    time.Duration
	ignoreNotFound bool
	minInterval    time.Duration
	resetOnWake    bool
	stateFile      string
	showVersion    bool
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

	if opts.showVersion {
		fmt.Println(version.String())
		return 0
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
	fs.DurationVar(&opts.waitIdle, "wait-idle", 0, "Wait until keyboard/mouse/trackpad input has been idle for this duration before resetting (e.g. 5s)")
	fs.DurationVar(&opts.idleTimeout, "idle-timeout", defaultIdleTimeout, "Maximum time to wait for system idle when -wait-idle is set")
	fs.BoolVar(&opts.ignoreNotFound, "ignore-not-found", false, "Exit 0 without error when no USB trackpad is connected in -mode usb")
	fs.DurationVar(&opts.minInterval, "min-interval", 0, "Minimum real time between scheduled resets (e.g. 1h); skips if not due")
	fs.BoolVar(&opts.resetOnWake, "reset-on-wake", false, "Trigger a scheduled reset when macOS has woken from sleep since the last handled wake")
	fs.StringVar(&opts.stateFile, "state-file", "", "Path to scheduled reset state file (defaults to ~/Library/Caches/reset-magic-trackpad/state.json)")
	fs.BoolVar(&opts.showVersion, "version", false, "Print version information and exit")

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

	scheduled := opts.minInterval > 0 || opts.resetOnWake
	var (
		statePath string
		wakeTime  time.Time
		reason    string
	)
	if scheduled {
		var err error
		statePath, err = resolveStatePath(opts.stateFile)
		if err != nil {
			return err
		}

		st, err := util.LoadResetState(statePath)
		if err != nil {
			logrus.Warnf("Failed to load reset state (%v); proceeding with empty state", err)
		}

		if opts.resetOnWake {
			wt, wakeErr := util.GetLastWakeTime()
			if wakeErr != nil {
				logrus.Warnf("Failed to check system wake time: %v", wakeErr)
			} else {
				wakeTime = wt
			}
		}

		var shouldRun bool
		shouldRun, reason = util.ShouldReset(st, time.Now(), wakeTime, opts.minInterval, opts.resetOnWake)
		if !shouldRun {
			logrus.Debug("Scheduled reset not due yet; skipping")
			return nil
		}
		logrus.Debugf("Scheduled reset due: %s", reason)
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

	performed, err := executeReset(ctx, opts, usbOpts, btOpts, reason)
	if err != nil {
		return err
	}

	if scheduled && performed {
		newState := util.ResetState{
			LastResetAt:       time.Now(),
			LastWakeHandledAt: wakeTime,
		}
		if saveErr := util.SaveResetState(statePath, newState); saveErr != nil {
			logrus.Warnf("Failed to save reset state to %s: %v", statePath, saveErr)
		}
	}

	return nil
}

func resolveStatePath(override string) (string, error) {
	if s := strings.TrimSpace(override); s != "" {
		return s, nil
	}
	return util.DefaultStateFilePath()
}

func executeReset(ctx context.Context, opts options, usbOpts usb.Options, btOpts bluetooth.Options, reason string) (bool, error) {
	switch opts.mode {
	case modeUSB:
		if opts.waitIdle > 0 || opts.ignoreNotFound {
			found, err := usb.HasMatchingDevice(usbOpts)
			if err != nil {
				return false, err
			}
			if !found {
				if opts.ignoreNotFound {
					logrus.Debug("No USB trackpad found; skipping")
					return false, nil
				}
				return false, fmt.Errorf("%w; check the cable connection or run with -list", usb.ErrNoDeviceFound)
			}
		}

		if ok, err := waitIfConfigured(ctx, opts); err != nil || !ok {
			return false, err
		}

		if reason != "" {
			logrus.Infof("Scheduled reset triggered (%s)", reason)
		}

		err := usb.Reset(usbOpts)
		if errors.Is(err, usb.ErrNoDeviceFound) {
			if opts.ignoreNotFound {
				logrus.Debug("No USB trackpad found; skipping")
				return false, nil
			}
			return false, fmt.Errorf("%w; check the cable connection or run with -list", err)
		}
		return err == nil, err

	case modeBluetooth:
		if ok, err := waitIfConfigured(ctx, opts); err != nil || !ok {
			return false, err
		}
		if reason != "" {
			logrus.Infof("Scheduled reset triggered (%s)", reason)
		}
		err := bluetooth.Reset(ctx, btOpts)
		return err == nil, err

	case modeAuto:
		if ok, err := waitIfConfigured(ctx, opts); err != nil || !ok {
			return false, err
		}
		if reason != "" {
			logrus.Infof("Scheduled reset triggered (%s)", reason)
		}
		err := usb.Reset(usbOpts)
		if err == nil {
			return true, nil
		}
		if !errors.Is(err, usb.ErrNoDeviceFound) {
			return false, err
		}

		logrus.Info("No USB trackpad found, falling back to Bluetooth")
		if btErr := bluetooth.Reset(ctx, btOpts); btErr != nil {
			return false, fmt.Errorf("USB trackpad not found and Bluetooth reset failed: %w", btErr)
		}
		return true, nil

	case modeAll:
		if ok, err := waitIfConfigured(ctx, opts); err != nil || !ok {
			return false, err
		}
		if reason != "" {
			logrus.Infof("Scheduled reset triggered (%s)", reason)
		}
		err := runFullReset(ctx, usbOpts, btOpts)
		return err == nil, err

	default:
		return false, fmt.Errorf("unsupported mode: %s", opts.mode)
	}
}

func waitIfConfigured(ctx context.Context, opts options) (bool, error) {
	if opts.waitIdle <= 0 {
		return true, nil
	}
	idle, err := util.WaitForIdle(ctx, opts.waitIdle, opts.idleTimeout)
	if err != nil {
		return false, err
	}
	if !idle {
		logrus.Infof("System remained active for %s; skipping reset", opts.idleTimeout)
		return false, nil
	}
	return true, nil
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
