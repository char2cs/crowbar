package script

type Repeat struct {
	Times int    `yaml:"times"`
	Steps []Step `yaml:"steps"`
}

func (r Repeat) Validate() error {
	if err := requireNonNegative("times", r.Times); err != nil {
		return err
	}
	return validateSteps(r.Steps)
}
