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

var trackpadNameKeywords = []string{
	"trackpad",     // English and most Latin-script locales (Magic Trackpad)
	"妙控板",          // Simplified Chinese (China)
	"触控板",          // Simplified Chinese (generic)
	"巧控板",          // Traditional Chinese (Taiwan)
	"觸控板",          // Traditional Chinese (Hong Kong / generic)
	"トラックパッド",      // Japanese
	"트랙패드",         // Korean
	"трекпад",      // Russian
	"pavé tactile", // French
	"panel táctil", // Spanish
	"แทร็คแพด",     // Thai
	"لوحة التعقب",  // Arabic
}

// IsTrackpadName reports whether a Bluetooth device name looks like an Apple Magic Trackpad
// across English and localized macOS device names.
func IsTrackpadName(name string) bool {
	lower := strings.ToLower(name)
	for _, kw := range trackpadNameKeywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}
