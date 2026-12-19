package env

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	DurationVar     = "CROWBAR_SOAK_DURATION"
	DefaultDuration = 5 * time.Minute
)

var ErrNoDuration = errors.New("soak: duration must be positive")

func DurationFrom(
	lookup func(string) string,
) (
	duration time.Duration,
	err error,
) {
	text := strings.TrimSpace(lookup(DurationVar))
	if text == "" {
		return DefaultDuration, nil
	}
	if duration, err = time.ParseDuration(text); err != nil {
		return 0, fmt.Errorf("duration from %s=%q: %w", DurationVar, text, err)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration from %s=%q: %w", DurationVar, text, ErrNoDuration)
	}
	return duration, nil
}
