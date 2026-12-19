package arrange

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
)

var ErrNoListener = errors.New("scenario: engine fixture needs at least one listener")

type EngineFixture struct {
	Listen []condition.Listener `yaml:"listen"`
}

func (e *EngineFixture) Validate() error {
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
