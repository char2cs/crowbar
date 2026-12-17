package soak

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

const (
	EnvDuration     = "CROWBAR_SOAK_DURATION"
	DefaultDuration = 5 * time.Minute
	fullWarmup      = time.Hour
	warmupThreshold = 2 * time.Hour
	samplesPerRun   = 240
	shortestSample  = time.Second
	longestSample   = time.Minute
)

var (
	ErrNoDuration = errors.New("soak: duration must be positive")
	ErrNoFakes    = errors.New("soak: set CROWBAR_FLOWS_FAKES, the soak never drives a real provider CLI")
)

type Config struct {
	Binary   engine.Binary
	Tables   fs.FS
	Workdir  string
	Fixture  string
	Script   string
	Duration time.Duration
}

type Window struct {
	Warmup   time.Duration
	Duration time.Duration
}

func DurationFrom(
	lookup func(string) string,
) (
	duration time.Duration,
	err error,
) {
	text := strings.TrimSpace(lookup(EnvDuration))
	if text == "" {
		return DefaultDuration, nil
	}
	if duration, err = time.ParseDuration(text); err != nil {
		return 0, fmt.Errorf("duration from %s=%q: %w", EnvDuration, text, err)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration from %s=%q: %w", EnvDuration, text, ErrNoDuration)
	}
	return duration, nil
}

func RequireFakes() error {
	if engine.FakesDir() == "" {
		return ErrNoFakes
	}
	return nil
}

func PlanWindow(
	duration time.Duration,
) Window {
	if duration >= warmupThreshold {
		return Window{Warmup: fullWarmup, Duration: duration}
	}
	return Window{Warmup: duration / 2, Duration: duration}
}

func (w Window) Interval() time.Duration {
	return min(max(w.Duration/samplesPerRun, shortestSample), longestSample)
}
