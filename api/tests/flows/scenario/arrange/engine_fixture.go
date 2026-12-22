package arrange

import (
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
)

const OwnerApp = "app"

var (
	ErrNoListener    = errors.New("scenario: engine fixture needs at least one listener")
	ErrUnknownOwner  = errors.New("scenario: the only engine owner is the app")
	ErrOwnedListener = errors.New("scenario: an engine the app owns takes no listeners")
)

type EngineFixture struct {
	Listen []condition.Listener `yaml:"listen"`
	Owner  string               `yaml:"owner"`
}

func (e *EngineFixture) Validate() error {
	if e.Owner != "" {
		return e.validateOwned()
	}
	if len(e.Listen) == 0 {
		return fmt.Errorf("validate engine: allowed %s: %w", condition.JoinNames(condition.Listeners()), ErrNoListener)
	}
	for _, listener := range e.Listen {
		if err := listener.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func (e *EngineFixture) validateOwned() error {
	if e.Owner != OwnerApp {
		return fmt.Errorf("validate engine: owner %q: %w", e.Owner, ErrUnknownOwner)
	}
	if len(e.Listen) > 0 {
		return fmt.Errorf("validate engine: owner %q: %w", e.Owner, ErrOwnedListener)
	}
	return nil
}

func AppOwnsEngine(
	declared []Fixture,
) bool {
	return slices.ContainsFunc(declared, func(fixture Fixture) bool {
		return fixture.Engine != nil && fixture.Engine.Owner == OwnerApp
	})
}
