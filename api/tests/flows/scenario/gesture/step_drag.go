package gesture

import "github.com/char2cs/crowbar/api/tests/flows/scenario/kind"

type StepDrag struct {
	From string `yaml:"from"`
	To   string `yaml:"to"`
}

func (d *StepDrag) Validate() error {
	if err := kind.RequireText("from", d.From); err != nil {
		return err
	}
	return kind.RequireText("to", d.To)
}
