package env

import (
	"errors"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

var ErrNoFakes = errors.New("soak: set CROWBAR_FLOWS_FAKES, the soak never drives a real provider CLI")

func RequireFakes() error {
	if engine.FakesDir() == "" {
		return ErrNoFakes
	}
	return nil
}
