package util

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestParseHIDIdleTime(t *testing.T) {
	t.Run("parses standard ioreg output", func(t *testing.T) {
		sample := []byte(`
+-o IOHIDSystem  <class IOHIDSystem>
    {
      "HIDIdleTime" = 5123456789
    }
`)
		got, err := ParseHIDIdleTime(sample)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := 5123456789 * time.Nanosecond
		if got != want {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("returns ErrIdleTimeNotFound when missing", func(t *testing.T) {
		_, err := ParseHIDIdleTime([]byte(`"OtherKey" = 123`))
		if !errors.Is(err, ErrIdleTimeNotFound) {
			t.Fatalf("got err %v, want ErrIdleTimeNotFound", err)
		}
	})

	t.Run("returns error for invalid number", func(t *testing.T) {
		_, err := ParseHIDIdleTime([]byte(`"HIDIdleTime" = notanumber`))
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}

func TestWaitForIdle(t *testing.T) {
	t.Run("returns immediately when already idle", func(t *testing.T) {
		calls := 0
		ok, err := waitForIdle(
			context.Background(),
			5*time.Second,
			time.Second,
			5*time.Millisecond,
			func(_ context.Context) (time.Duration, error) {
				calls++
				return 6 * time.Second, nil
			},
		)
		if err != nil || !ok {
			t.Fatalf("got (%v, %v), want (true, nil)", ok, err)
		}
		if calls != 1 {
			t.Fatalf("expected 1 call, got %d", calls)
		}
	})

	t.Run("waits until system becomes idle", func(t *testing.T) {
		samples := []time.Duration{1 * time.Second, 2 * time.Second, 6 * time.Second}
		idx := 0
		ok, err := waitForIdle(
			context.Background(),
			5*time.Second,
			200*time.Millisecond,
			5*time.Millisecond,
			func(_ context.Context) (time.Duration, error) {
				v := samples[idx]
				if idx < len(samples)-1 {
					idx++
				}
				return v, nil
			},
		)
		if err != nil || !ok {
			t.Fatalf("got (%v, %v), want (true, nil)", ok, err)
		}
	})

	t.Run("returns false when timeout expires while active", func(t *testing.T) {
		ok, err := waitForIdle(
			context.Background(),
			5*time.Second,
			25*time.Millisecond,
			5*time.Millisecond,
			func(_ context.Context) (time.Duration, error) {
				return 500 * time.Millisecond, nil
			},
		)
		if err != nil || ok {
			t.Fatalf("got (%v, %v), want (false, nil)", ok, err)
		}
	})
}
