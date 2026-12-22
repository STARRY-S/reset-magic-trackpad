// Package bluetooth resets paired Apple Magic Trackpads via the blueutil CLI.
package bluetooth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/STARRY-S/reset-magic-trackpad/pkg/util"
	"github.com/sirupsen/logrus"
)

const (
	// DefaultReconnectDelay is the wait duration between disconnect and reconnect.
	DefaultReconnectDelay = 1500 * time.Millisecond
	// DefaultConnectTimeout is the maximum time to wait for Bluetooth reconnection.
	DefaultConnectTimeout = 5 * time.Second

	pollInterval = 500 * time.Millisecond
)

var (
	// ErrBlueutilNotFound is returned when the blueutil CLI is not installed.
	ErrBlueutilNotFound = errors.New("blueutil is not installed; install it with: brew install blueutil")
	// ErrNoDeviceFound is returned when no paired Magic Trackpad can be detected.
	ErrNoDeviceFound = errors.New("no paired Magic Trackpad found")
)

// Device represents a paired Bluetooth device returned by blueutil JSON output.
type Device struct {
	Address   string `json:"address"`
	Name      string `json:"name"`
	Connected bool   `json:"connected"`
	Paired    bool   `json:"paired"`
}

// Options configures a Bluetooth trackpad reset operation.
type Options struct {
	MAC                string
	ReconnectDelay     time.Duration
	ConnectTimeout     time.Duration
	SkipIfDisconnected bool
}

// Client wraps calls to the blueutil binary so they can be tested without hardware side effects.
type Client struct {
	lookPath    func(file string) (string, error)
	runBlueutil func(ctx context.Context, args ...string) ([]byte, error)
}

// DefaultClient returns a Client backed by the local blueutil binary.
func DefaultClient() *Client {
	return &Client{
		lookPath: exec.LookPath,
		runBlueutil: func(ctx context.Context, args ...string) ([]byte, error) {
			// #nosec G204 -- executes the fixed blueutil binary with structured CLI flags.
			cmd := exec.CommandContext(ctx, "blueutil", args...)
			out, err := cmd.CombinedOutput()
			if err != nil {
				return out, fmt.Errorf("blueutil %s failed: %w (output: %s)", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
			}
			return out, nil
		},
	}
}

// Reset disconnects and reconnects the Magic Trackpad over Bluetooth using blueutil.
func Reset(ctx context.Context, opts Options) error {
	return DefaultClient().Reset(ctx, opts)
}

// ListDevices logs paired Bluetooth Magic Trackpad devices.
func ListDevices(ctx context.Context) error {
	return DefaultClient().ListDevices(ctx)
}

// FindTrackpad selects a Magic Trackpad from paired Bluetooth devices.
// It prefers a currently connected trackpad and falls back to the first paired match.
func FindTrackpad(devices []Device) (Device, error) {
	var fallback *Device
	for i := range devices {
		d := devices[i]
		if d.Address == "" || !util.IsTrackpadName(d.Name) {
			continue
		}
		if d.Connected {
			return d, nil
		}
		if fallback == nil {
			devCopy := d
			fallback = &devCopy
		}
	}
	if fallback != nil {
		return *fallback, nil
	}
	return Device{}, ErrNoDeviceFound
}

// ListPaired returns all paired Bluetooth devices reported by blueutil.
func (c *Client) ListPaired(ctx context.Context) ([]Device, error) {
	if err := c.ensureBlueutil(); err != nil {
		return nil, err
	}

	out, err := c.runBlueutil(ctx, "--paired", "--format", "json")
	if err != nil {
		return nil, fmt.Errorf("failed to list paired Bluetooth devices: %w", err)
	}

	var devices []Device
	if err := json.Unmarshal(out, &devices); err != nil {
		return nil, fmt.Errorf("failed to parse blueutil JSON output: %w", err)
	}

	return devices, nil
}

// ListDevices logs all paired Bluetooth devices that match Magic Trackpad naming.
func (c *Client) ListDevices(ctx context.Context) error {
	logrus.Debug("Listing paired Bluetooth Magic Trackpads...")

	devices, err := c.ListPaired(ctx)
	if err != nil {
		return err
	}

	var count int
	for _, d := range devices {
		if !util.IsTrackpadName(d.Name) {
			continue
		}
		count++
		logrus.Infof("Bluetooth: %q (%s, connected=%t)", d.Name, d.Address, d.Connected)
	}

	if count == 0 {
		logrus.Info("No paired Bluetooth Magic Trackpad found")
	}

	return nil
}

// Reset disconnects and reconnects the target Bluetooth trackpad, verifying reconnection.
func (c *Client) Reset(ctx context.Context, opts Options) error {
	if err := c.ensureBlueutil(); err != nil {
		return err
	}

	delay := opts.ReconnectDelay
	if delay <= 0 {
		delay = DefaultReconnectDelay
	}
	timeout := opts.ConnectTimeout
	if timeout <= 0 {
		timeout = DefaultConnectTimeout
	}

	mac := strings.TrimSpace(opts.MAC)
	label := mac
	if mac == "" {
		logrus.Debug("No Bluetooth MAC specified; auto-detecting paired Magic Trackpad...")
		devices, err := c.ListPaired(ctx)
		if err != nil {
			return err
		}
		dev, err := FindTrackpad(devices)
		if err != nil {
			return fmt.Errorf("%w; specify -mac or set TRACKPAD_MAC", err)
		}
		mac = dev.Address
		label = fmt.Sprintf("%s, %s", dev.Name, mac)
		logrus.Debugf("Detected Bluetooth trackpad: %q (address=%s, connected=%t)", dev.Name, mac, dev.Connected)
	}

	if opts.SkipIfDisconnected {
		connected, err := c.isConnected(ctx, mac)
		if err != nil {
			return fmt.Errorf("failed to check Bluetooth connection state: %w", err)
		}
		if !connected {
			logrus.Infof("Bluetooth trackpad (%s) is not connected (likely in USB mode); skipping Bluetooth reset", label)
			return nil
		}
	}

	logrus.Infof("Resetting Bluetooth trackpad (%s)...", label)
	logrus.Debugf("Disconnecting Bluetooth trackpad (%s)...", mac)
	if _, err := c.runBlueutil(ctx, "--disconnect", mac); err != nil {
		return fmt.Errorf("failed to disconnect Bluetooth trackpad: %w", err)
	}

	logrus.Debugf("Waiting %s before reconnecting Bluetooth trackpad...", delay)
	if err := sleepWithContext(ctx, delay); err != nil {
		return err
	}

	logrus.Debugf("Reconnecting Bluetooth trackpad (%s)...", mac)
	if _, err := c.runBlueutil(ctx, "--connect", mac); err != nil {
		return fmt.Errorf("failed to reconnect Bluetooth trackpad (ensure it is powered on and not connected via USB): %w", err)
	}

	if err := c.waitUntilConnected(ctx, mac, timeout); err != nil {
		return err
	}

	logrus.Info("Bluetooth trackpad reconnected")
	return nil
}

func (c *Client) ensureBlueutil() error {
	if _, err := c.lookPath("blueutil"); err != nil {
		return ErrBlueutilNotFound
	}
	return nil
}

func (c *Client) isConnected(ctx context.Context, mac string) (bool, error) {
	out, err := c.runBlueutil(ctx, "--is-connected", mac)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(out)) == "1", nil
}

func (c *Client) waitUntilConnected(ctx context.Context, mac string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		connected, err := c.isConnected(ctx, mac)
		if err == nil && connected {
			return nil
		}

		remaining := time.Until(deadline)
		if remaining <= 0 {
			return fmt.Errorf("reconnect command was sent, but Bluetooth trackpad (%s) did not report connected within %s", mac, timeout)
		}

		wait := pollInterval
		if remaining < wait {
			wait = remaining
		}
		if err := sleepWithContext(ctx, wait); err != nil {
			return err
		}
	}
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
