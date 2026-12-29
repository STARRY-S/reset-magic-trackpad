package util

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// ResetState persists timestamps of the last successful reset and last handled system wake.
type ResetState struct {
	LastResetAt       time.Time `json:"last_reset_at,omitempty"`
	LastWakeHandledAt time.Time `json:"last_wake_handled_at,omitempty"`
}

// DefaultStateFilePath returns the default cache path for storing scheduled reset state.
func DefaultStateFilePath() (string, error) {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("failed to locate user cache directory: %w", err)
	}
	return filepath.Join(cacheDir, "reset-magic-trackpad", "state.json"), nil
}

// LoadResetState loads ResetState from path. A missing file returns an empty state with no error.
func LoadResetState(path string) (ResetState, error) {
	// #nosec G304 -- state file path is explicitly configured by the user or derived from UserCacheDir.
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ResetState{}, nil
		}
		return ResetState{}, fmt.Errorf("failed to read state file %s: %w", path, err)
	}

	var st ResetState
	if err := json.Unmarshal(data, &st); err != nil {
		return ResetState{}, fmt.Errorf("failed to parse state file %s: %w", path, err)
	}
	return st, nil
}

// SaveResetState atomically writes ResetState to path.
func SaveResetState(path string, st ResetState) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("failed to create state directory %s: %w", dir, err)
	}

	normalized := ResetState{
		LastResetAt:       truncateIfNonZero(st.LastResetAt),
		LastWakeHandledAt: truncateIfNonZero(st.LastWakeHandledAt),
	}
	data, err := json.MarshalIndent(normalized, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode state: %w", err)
	}
	data = append(data, '\n')

	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o600); err != nil {
		return fmt.Errorf("failed to write temporary state file %s: %w", tmpPath, err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("failed to replace state file %s: %w", path, err)
	}
	return nil
}

// ShouldReset decides whether a scheduled reset should run now based on wall-clock interval
// and macOS sleep/wake events, returning (shouldRun, reason).
func ShouldReset(st ResetState, now, wakeTime time.Time, minInterval time.Duration, resetOnWake bool) (bool, string) {
	if resetOnWake && !wakeTime.IsZero() && wakeTime.Unix() > 0 {
		w := wakeTime.Truncate(time.Second)
		handled := st.LastWakeHandledAt.Truncate(time.Second)
		if handled.IsZero() || w.After(handled) {
			return true, "wake from sleep"
		}
	}

	if minInterval > 0 {
		if st.LastResetAt.IsZero() {
			return true, "initial scheduled reset"
		}
		// Compare wall-clock timestamps (Unix seconds) rather than monotonic time.
		elapsed := time.Duration(now.Unix()-st.LastResetAt.Unix()) * time.Second
		if elapsed >= minInterval {
			return true, fmt.Sprintf("interval elapsed (%s >= %s)", elapsed, minInterval)
		}
	}

	return false, ""
}

func truncateIfNonZero(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	return t.Truncate(time.Second)
}
