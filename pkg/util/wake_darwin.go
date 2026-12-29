//go:build darwin

package util

import (
	"fmt"
	"time"

	"golang.org/x/sys/unix"
)

// GetLastWakeTime returns the kernel timestamp of the most recent system wake from sleep.
// Returns the zero time if the system has not slept since boot.
func GetLastWakeTime() (time.Time, error) {
	tv, err := unix.SysctlTimeval("kern.waketime")
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to read kern.waketime: %w", err)
	}
	if tv.Sec <= 0 {
		return time.Time{}, nil
	}
	// Truncate to whole seconds so comparisons stay stable across JSON serialization.
	return time.Unix(tv.Sec, 0), nil
}
