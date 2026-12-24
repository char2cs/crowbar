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
	time.Duration,
	error,
) {
	return positiveFrom(lookup, DurationVar, DefaultDuration, ErrNoDuration)
}

func positiveFrom(
	lookup func(string) string,
	variable string,
	fallback time.Duration,
	refused error,
) (
	duration time.Duration,
	err error,
) {
	text := strings.TrimSpace(lookup(variable))
	if text == "" {
		return fallback, nil
	}
	if duration, err = time.ParseDuration(text); err != nil {
		return 0, fmt.Errorf("read %s=%q: %w", variable, text, err)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("read %s=%q: %w", variable, text, refused)
	}
	return duration, nil
}
