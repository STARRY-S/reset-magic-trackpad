package util

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseUint16 parses a hex (0x...) or decimal string into a uint16 value.
func ParseUint16(raw string) (uint16, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, fmt.Errorf("empty numeric value")
	}
	v, err := strconv.ParseUint(s, 0, 16)
	if err != nil {
		return 0, fmt.Errorf("invalid 16-bit integer %q: %w", raw, err)
	}
	return uint16(v), nil
}

// IsTrackpadName reports whether a Bluetooth device name looks like an Apple Magic Trackpad.
func IsTrackpadName(name string) bool {
	lower := strings.ToLower(name)
	return strings.Contains(lower, "trackpad") || strings.Contains(name, "妙控板")
}
