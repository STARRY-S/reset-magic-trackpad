package util

import (
	"path/filepath"
	"testing"
	"time"
)

func TestLoadAndSaveResetState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "state.json")

	// Missing file returns zero state without error.
	st, err := LoadResetState(path)
	if err != nil {
		t.Fatalf("LoadResetState missing file unexpected error: %v", err)
	}
	if !st.LastResetAt.IsZero() || !st.LastWakeHandledAt.IsZero() {
		t.Fatalf("expected zero state, got %+v", st)
	}

	now := time.Date(2026, 12, 29, 10, 30, 15, 123456000, time.UTC)
	wake := time.Date(2026, 12, 29, 10, 17, 51, 987654000, time.UTC)

	if err := SaveResetState(path, ResetState{LastResetAt: now, LastWakeHandledAt: wake}); err != nil {
		t.Fatalf("SaveResetState unexpected error: %v", err)
	}

	loaded, err := LoadResetState(path)
	if err != nil {
		t.Fatalf("LoadResetState unexpected error: %v", err)
	}
	if !loaded.LastResetAt.Equal(now.Truncate(time.Second)) {
		t.Errorf("LastResetAt = %v, want %v", loaded.LastResetAt, now.Truncate(time.Second))
	}
	if !loaded.LastWakeHandledAt.Equal(wake.Truncate(time.Second)) {
		t.Errorf("LastWakeHandledAt = %v, want %v", loaded.LastWakeHandledAt, wake.Truncate(time.Second))
	}
}

func TestShouldReset(t *testing.T) {
	base := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name        string
		state       ResetState
		now         time.Time
		wakeTime    time.Time
		minInterval time.Duration
		resetOnWake bool
		want        bool
	}{
		{
			name:        "triggers on initial run when state is empty",
			state:       ResetState{},
			now:         base,
			minInterval: 3 * time.Hour,
			want:        true,
		},
		{
			name: "skips when interval not elapsed and no new wake",
			state: ResetState{
				LastResetAt:       base,
				LastWakeHandledAt: base.Add(-10 * time.Minute),
			},
			now:         base.Add(1 * time.Hour),
			wakeTime:    base.Add(-10 * time.Minute),
			minInterval: 3 * time.Hour,
			resetOnWake: true,
			want:        false,
		},
		{
			name: "ignores subsecond jitter on already handled wake",
			state: ResetState{
				LastResetAt:       base,
				LastWakeHandledAt: base.Add(-10 * time.Minute),
			},
			now:         base.Add(1 * time.Minute),
			wakeTime:    base.Add(-10*time.Minute + 459*time.Millisecond),
			minInterval: 3 * time.Hour,
			resetOnWake: true,
			want:        false,
		},
		{
			name: "triggers immediately on new wake from sleep even before 3h",
			state: ResetState{
				LastResetAt:       base,
				LastWakeHandledAt: base.Add(-1 * time.Hour),
			},
			now:         base.Add(20 * time.Minute),
			wakeTime:    base.Add(19 * time.Minute),
			minInterval: 3 * time.Hour,
			resetOnWake: true,
			want:        true,
		},
		{
			name: "triggers when wall-clock interval elapsed without new wake",
			state: ResetState{
				LastResetAt:       base,
				LastWakeHandledAt: base.Add(-1 * time.Hour),
			},
			now:         base.Add(3 * time.Hour),
			wakeTime:    base.Add(-1 * time.Hour),
			minInterval: 3 * time.Hour,
			resetOnWake: true,
			want:        true,
		},
		{
			name: "does not trigger on zero wakeTime when interval not elapsed",
			state: ResetState{
				LastResetAt: base,
			},
			now:         base.Add(30 * time.Minute),
			wakeTime:    time.Time{},
			minInterval: 3 * time.Hour,
			resetOnWake: true,
			want:        false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := ShouldReset(tc.state, tc.now, tc.wakeTime, tc.minInterval, tc.resetOnWake)
			if got != tc.want {
				t.Errorf("ShouldReset() = %v, want %v", got, tc.want)
			}
		})
	}
}
