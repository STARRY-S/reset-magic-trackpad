//go:build !darwin

package util

import "time"

// GetLastWakeTime returns the zero time on non-macOS platforms.
func GetLastWakeTime() (time.Time, error) {
	return time.Time{}, nil
}
