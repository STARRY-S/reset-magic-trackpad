package cmd

import (
	"testing"
	"time"

	"github.com/google/gousb"
)

func TestParseFlags(t *testing.T) {
	t.Setenv("DEBUG", "")
	t.Setenv("TRACKPAD_MAC", "")

	opts, err := parseFlags([]string{
		"-mode", "bt",
		"-pid", "0x0265",
		"-mac", "aa-bb-cc-dd-ee-ff",
		"-delay", "2s",
		"-timeout", "8s",
		"-wait-idle", "5s",
		"-idle-timeout", "3m",
		"-ignore-not-found",
		"-min-interval", "3h",
		"-reset-on-wake",
		"-state-file", "/tmp/trackpad-state.json",
		"-debug",
		"-list",
	})
	if err != nil {
		t.Fatalf("parseFlags unexpected error: %v", err)
	}
	if opts.mode != modeBluetooth {
		t.Errorf("mode = %q, want %q", opts.mode, modeBluetooth)
	}
	if !opts.hasPID || opts.pid != gousb.ID(0x0265) {
		t.Errorf("pid = (%v, %#x), want (true, 0x0265)", opts.hasPID, opts.pid)
	}
	if opts.mac != "aa-bb-cc-dd-ee-ff" {
		t.Errorf("mac = %q, want aa-bb-cc-dd-ee-ff", opts.mac)
	}
	if opts.reconnectDelay != 2*time.Second || opts.connectTimeout != 8*time.Second {
		t.Errorf("durations = (%v, %v), want (2s, 8s)", opts.reconnectDelay, opts.connectTimeout)
	}
	if opts.waitIdle != 5*time.Second || opts.idleTimeout != 3*time.Minute || !opts.ignoreNotFound {
		t.Errorf("idle opts = (%v, %v, %v), want (5s, 3m, true)", opts.waitIdle, opts.idleTimeout, opts.ignoreNotFound)
	}
	if opts.minInterval != 3*time.Hour || !opts.resetOnWake || opts.stateFile != "/tmp/trackpad-state.json" {
		t.Errorf("schedule opts = (%v, %v, %q), want (3h, true, /tmp/trackpad-state.json)", opts.minInterval, opts.resetOnWake, opts.stateFile)
	}
	if !opts.debug || !opts.listAll {
		t.Errorf("debug=%v listAll=%v, want both true", opts.debug, opts.listAll)
	}
}

func TestParseFlagsVersion(t *testing.T) {
	opts, err := parseFlags([]string{"-version"})
	if err != nil {
		t.Fatalf("parseFlags(-version) unexpected error: %v", err)
	}
	if !opts.showVersion {
		t.Error("expected showVersion to be true")
	}
}

func TestParseFlagsDefaultMode(t *testing.T) {
	opts, err := parseFlags(nil)
	if err != nil {
		t.Fatalf("parseFlags(nil) unexpected error: %v", err)
	}
	if opts.mode != modeAll {
		t.Errorf("default mode = %q, want %q", opts.mode, modeAll)
	}
}

func TestParseFlagsFullMode(t *testing.T) {
	for _, raw := range []string{"full", "all"} {
		opts, err := parseFlags([]string{"-mode", raw})
		if err != nil {
			t.Fatalf("parseFlags(-mode %s) unexpected error: %v", raw, err)
		}
		if opts.mode != modeAll {
			t.Errorf("parseFlags(-mode %s) mode = %q, want %q", raw, opts.mode, modeAll)
		}
	}
}

func TestParseFlagsInvalidMode(t *testing.T) {
	if _, err := parseFlags([]string{"-mode", "wifi"}); err == nil {
		t.Fatal("expected error for invalid mode, got nil")
	}
}

func TestParseFlagsInvalidPID(t *testing.T) {
	if _, err := parseFlags([]string{"-pid", "bad"}); err == nil {
		t.Fatal("expected error for invalid pid, got nil")
	}
}
