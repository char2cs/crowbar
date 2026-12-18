package sequence

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
)

type Repeat struct {
	Times int    `yaml:"times"`
	Steps []Step `yaml:"steps"`
}

func (r Repeat) Validate() error {
	if err := contract.RequireNonNegative("times", r.Times); err != nil {
		return err
	}
	return ValidateSteps(r.Steps)
}
