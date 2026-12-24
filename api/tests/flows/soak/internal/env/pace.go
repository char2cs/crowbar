package env

import (
	"errors"
	"time"
)

const (
	PaceVar     = "CROWBAR_SOAK_PACE"
	DefaultPace = time.Second
)

var ErrNoPace = errors.New("soak: pace must be positive")

func PaceFrom(
	lookup func(string) string,
) (
	time.Duration,
	error,
) {
	return positiveFrom(lookup, PaceVar, DefaultPace, ErrNoPace)
}
