package progress

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
)

type Plan struct {
	Steps   []PlanItem `yaml:"steps"`
	Message string     `yaml:"message"`
}

func (p Plan) Validate() error {
	if len(p.Steps) == 0 {
		return fmt.Errorf("require steps: %w", contract.ErrMissingField)
	}
	return nil
}
