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
	ErrLostStreams   = errors.New("scenario: lost-streams is a positive number for an engine the app owns")
)

type EngineFixture struct {
	Listen []condition.Listener `yaml:"listen"`
	Owner  string               `yaml:"owner"`

	LostStreams int `yaml:"lost-streams"`
}

func (e *EngineFixture) Validate() error {
	lost := e.LostStreams != 0
	misplaced := lost && e.Owner == ""
	if misplaced || e.LostStreams < 0 {
		return fmt.Errorf("validate engine: lost-streams %d: %w", e.LostStreams, ErrLostStreams)
	}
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

func LostStreamsOf(
	declared []Fixture,
) int {
	for _, fixture := range declared {
		if fixture.Engine != nil {
			return fixture.Engine.LostStreams
		}
	}
	return 0
}

func AppOwnsEngine(
	declared []Fixture,
) bool {
	return slices.ContainsFunc(declared, func(fixture Fixture) bool {
		return fixture.Engine != nil && fixture.Engine.Owner == OwnerApp
	})
}
