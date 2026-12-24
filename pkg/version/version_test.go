package version

import (
	"strings"
	"testing"
)

func TestString(t *testing.T) {
	got := String()
	if !strings.HasPrefix(got, "reset-magic-trackpad ") {
		t.Fatalf("unexpected version string: %q", got)
	}
	if !strings.Contains(got, "commit=") || !strings.Contains(got, "built=") {
		t.Fatalf("version string missing metadata: %q", got)
	}
}
