package script

import "fmt"

type Retry struct {
	Tool  `yaml:",inline"`
	After []Step `yaml:"after"`
}

func (r Retry) Validate() error {
	if r.Ask == nil {
		return fmt.Errorf("require ask: %w", ErrMissingField)
	}
	if err := r.Tool.Validate(); err != nil {
		return err
	}
	return validateSteps(r.After)
}
