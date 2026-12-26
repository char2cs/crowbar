package env

import (
	"errors"

	domainprovider "github.com/char2cs/crowbar/api/tests/flows/engine/provider"
)

var ErrNoFakes = errors.New("soak: set CROWBAR_FLOWS_FAKES, the soak never drives a real provider CLI")

func RequireFakes() error {
	if domainprovider.FakesDir() == "" {
		return ErrNoFakes
	}
	return nil
}
