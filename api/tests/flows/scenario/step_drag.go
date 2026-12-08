package scenario

type StepDrag struct {
	From string `yaml:"from"`
	To   string `yaml:"to"`
}

func (d *StepDrag) Validate() error {
	if err := requireText("from", d.From); err != nil {
		return err
	}
	return requireText("to", d.To)
}
