package util

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

const (
	ioregPath        = "/usr/sbin/ioreg"
	idlePollInterval = time.Second
)

// ErrIdleTimeNotFound is returned when HIDIdleTime cannot be found in ioreg output.
var ErrIdleTimeNotFound = errors.New("HIDIdleTime not found in ioreg output")

// GetHIDIdleTime returns how long macOS HID input (keyboard/mouse/trackpad) has been idle.
func GetHIDIdleTime(ctx context.Context) (time.Duration, error) {
	cmd := exec.CommandContext(ctx, ioregPath, "-c", "IOHIDSystem")
	out, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("failed to query IOHIDSystem idle time: %w", err)
	}
	return ParseHIDIdleTime(out)
}

// ParseHIDIdleTime extracts the HIDIdleTime duration (nanoseconds) from `ioreg -c IOHIDSystem` output.
func ParseHIDIdleTime(output []byte) (time.Duration, error) {
	scanner := bufio.NewScanner(bytes.NewReader(output))
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.Contains(line, `"HIDIdleTime"`) {
			continue
		}
		_, rhs, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		ns, err := strconv.ParseInt(strings.TrimSpace(rhs), 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid HIDIdleTime value %q: %w", strings.TrimSpace(rhs), err)
		}
		if ns < 0 {
			ns = 0
		}
		return time.Duration(ns), nil
	}
	if err := scanner.Err(); err != nil {
		return 0, fmt.Errorf("failed to read ioreg output: %w", err)
	}
	return 0, ErrIdleTimeNotFound
}

// WaitForIdle waits until system HID input has been idle for at least minIdle,
// giving up after maxWait. It returns true if the system became idle, or false if maxWait elapsed.
func WaitForIdle(ctx context.Context, minIdle, maxWait time.Duration) (bool, error) {
	return waitForIdle(ctx, minIdle, maxWait, idlePollInterval, GetHIDIdleTime)
}

func waitForIdle(
	ctx context.Context,
	minIdle, maxWait, pollInterval time.Duration,
	getIdle func(context.Context) (time.Duration, error),
) (bool, error) {
	if minIdle <= 0 {
		return true, nil
	}

	idle, err := getIdle(ctx)
	if err != nil {
		return false, err
	}
	if idle >= minIdle {
		logrus.Debugf("System is idle (%s >= %s)", idle.Round(time.Millisecond), minIdle)
		return true, nil
	}
	if maxWait <= 0 {
		return false, nil
	}

	logrus.Debugf("System is active (idle=%s < %s); waiting up to %s for idle...", idle.Round(time.Millisecond), minIdle, maxWait)
	deadline := time.Now().Add(maxWait)

	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return false, nil
		}

		wait := pollInterval
		if wait <= 0 {
			wait = time.Second
		}
		if remaining < wait {
			wait = remaining
		}

		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return false, ctx.Err()
		case <-timer.C:
		}

		idle, err = getIdle(ctx)
		if err != nil {
			return false, err
		}
		if idle >= minIdle {
			logrus.Debugf("System became idle (%s >= %s)", idle.Round(time.Millisecond), minIdle)
			return true, nil
		}
	}
}
