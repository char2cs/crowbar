package sequence

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/toolcall"
)

type Retry struct {
	toolcall.Tool `yaml:",inline"`
	After         []Step `yaml:"after"`
}

func (r Retry) Validate() error {
	if r.Ask == nil {
		return fmt.Errorf("require ask: %w", contract.ErrMissingField)
	}
	if err := r.Tool.Validate(); err != nil {
		return err
	}
	return ValidateSteps(r.After)
}
