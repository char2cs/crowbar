package scenario

import (
	"errors"
	"fmt"
)

var ErrNoListener = errors.New("scenario: engine fixture needs at least one listener")

type EngineFixture struct {
	Listen []Listener `yaml:"listen"`
}

func (e *EngineFixture) Validate() error {
	if len(e.Listen) == 0 {
		return fmt.Errorf("validate engine: allowed %s: %w", joinNames(listeners()), ErrNoListener)
	}
	for _, listener := range e.Listen {
		if err := listener.Validate(); err != nil {
			return err
		}
	}
	return nil
}
