package bluetooth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestFindTrackpad(t *testing.T) {
	t.Run("prefers connected trackpad", func(t *testing.T) {
		devices := []Device{
			{Address: "aa-bb-cc-dd-ee-01", Name: "AirPods", Connected: true, Paired: true},
			{Address: "aa-bb-cc-dd-ee-02", Name: "Magic Trackpad", Connected: false, Paired: true},
			{Address: "aa-bb-cc-dd-ee-03", Name: "Work Trackpad", Connected: true, Paired: true},
		}
		got, err := FindTrackpad(devices)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Address != "aa-bb-cc-dd-ee-03" {
			t.Fatalf("got address %q, want aa-bb-cc-dd-ee-03", got.Address)
		}
	})

	t.Run("falls back to disconnected paired trackpad", func(t *testing.T) {
		devices := []Device{
			{Address: "aa-bb-cc-dd-ee-02", Name: "Magic Trackpad", Connected: false, Paired: true},
		}
		got, err := FindTrackpad(devices)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Address != "aa-bb-cc-dd-ee-02" {
			t.Fatalf("got address %q, want aa-bb-cc-dd-ee-02", got.Address)
		}
	})

	t.Run("returns ErrNoDeviceFound when missing", func(t *testing.T) {
		_, err := FindTrackpad([]Device{
			{Address: "aa-bb-cc-dd-ee-01", Name: "Magic Keyboard", Connected: true, Paired: true},
		})
		if !errors.Is(err, ErrNoDeviceFound) {
			t.Fatalf("got err %v, want ErrNoDeviceFound", err)
		}
	})
}

func TestClientResetAutoDetectSuccess(t *testing.T) {
	var calls []string
	client := &Client{
		lookPath: func(_ string) (string, error) {
			return "/opt/homebrew/bin/blueutil", nil
		},
		runBlueutil: func(_ context.Context, args ...string) ([]byte, error) {
			calls = append(calls, "blueutil "+strings.Join(args, " "))
			switch args[0] {
			case "--paired":
				return []byte(`[{"address":"11-22-33-44-55-66","name":"Magic Trackpad","connected":true,"paired":true}]`), nil
			case "--disconnect", "--connect":
				return nil, nil
			case "--is-connected":
				return []byte("1\n"), nil
			default:
				return nil, errors.New("unexpected command")
			}
		},
	}

	err := client.Reset(context.Background(), Options{
		ReconnectDelay: 5 * time.Millisecond,
		ConnectTimeout: 100 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("Reset() unexpected error: %v", err)
	}

	wantCalls := []string{
		"blueutil --paired --format json",
		"blueutil --disconnect 11-22-33-44-55-66",
		"blueutil --connect 11-22-33-44-55-66",
		"blueutil --is-connected 11-22-33-44-55-66",
	}
	if len(calls) != len(wantCalls) {
		t.Fatalf("got %d calls (%v), want %d (%v)", len(calls), calls, len(wantCalls), wantCalls)
	}
	for i := range wantCalls {
		if calls[i] != wantCalls[i] {
			t.Errorf("call[%d] = %q, want %q", i, calls[i], wantCalls[i])
		}
	}
}

func TestClientResetMissingBlueutil(t *testing.T) {
	client := &Client{
		lookPath: func(_ string) (string, error) {
			return "", errors.New("not found")
		},
	}

	err := client.Reset(context.Background(), Options{MAC: "11-22-33-44-55-66"})
	if !errors.Is(err, ErrBlueutilNotFound) {
		t.Fatalf("got err %v, want ErrBlueutilNotFound", err)
	}
}

func TestClientResetReconnectTimeout(t *testing.T) {
	client := &Client{
		lookPath: func(_ string) (string, error) {
			return "/opt/homebrew/bin/blueutil", nil
		},
		runBlueutil: func(_ context.Context, args ...string) ([]byte, error) {
			if args[0] == "--is-connected" {
				return []byte("0\n"), nil
			}
			return nil, nil
		},
	}

	err := client.Reset(context.Background(), Options{
		MAC:            "11-22-33-44-55-66",
		ReconnectDelay: 5 * time.Millisecond,
		ConnectTimeout: 20 * time.Millisecond,
	})
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
}

func TestClientResetSkipIfDisconnected(t *testing.T) {
	t.Run("skips disconnect and connect when already disconnected", func(t *testing.T) {
		var calls []string
		client := &Client{
			lookPath: func(_ string) (string, error) {
				return "/opt/homebrew/bin/blueutil", nil
			},
			runBlueutil: func(_ context.Context, args ...string) ([]byte, error) {
				calls = append(calls, "blueutil "+strings.Join(args, " "))
				if args[0] == "--is-connected" {
					return []byte("0\n"), nil
				}
				return nil, errors.New("should not disconnect or connect when disconnected")
			},
		}

		err := client.Reset(context.Background(), Options{
			MAC:                "11-22-33-44-55-66",
			SkipIfDisconnected: true,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(calls) != 1 || calls[0] != "blueutil --is-connected 11-22-33-44-55-66" {
			t.Fatalf("unexpected calls: %v", calls)
		}
	})

	t.Run("resets normally when connected", func(t *testing.T) {
		var calls []string
		client := &Client{
			lookPath: func(_ string) (string, error) {
				return "/opt/homebrew/bin/blueutil", nil
			},
			runBlueutil: func(_ context.Context, args ...string) ([]byte, error) {
				calls = append(calls, "blueutil "+strings.Join(args, " "))
				if args[0] == "--is-connected" {
					return []byte("1\n"), nil
				}
				return nil, nil
			},
		}

		err := client.Reset(context.Background(), Options{
			MAC:                "11-22-33-44-55-66",
			ReconnectDelay:     5 * time.Millisecond,
			ConnectTimeout:     100 * time.Millisecond,
			SkipIfDisconnected: true,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		wantCalls := []string{
			"blueutil --is-connected 11-22-33-44-55-66",
			"blueutil --disconnect 11-22-33-44-55-66",
			"blueutil --connect 11-22-33-44-55-66",
			"blueutil --is-connected 11-22-33-44-55-66",
		}
		if len(calls) != len(wantCalls) {
			t.Fatalf("got %d calls (%v), want %d (%v)", len(calls), calls, len(wantCalls), wantCalls)
		}
		for i := range wantCalls {
			if calls[i] != wantCalls[i] {
				t.Errorf("call[%d] = %q, want %q", i, calls[i], wantCalls[i])
			}
		}
	})
}
