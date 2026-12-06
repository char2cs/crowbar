package script

import "fmt"

type Plan struct {
	Steps   []PlanItem `yaml:"steps"`
	Message string     `yaml:"message"`
}

func (p Plan) Validate() error {
	if len(p.Steps) == 0 {
		return fmt.Errorf("require steps: %w", ErrMissingField)
	}
	return nil
}
