package inspect

import "github.com/char2cs/crowbar/api/tests/flows/scenario/kind"

type PaneEval struct {
	Label  string `yaml:"label"`
	Script string `yaml:"script"`
}

func (p *PaneEval) Validate() error {
	if err := kind.RequireText("label", p.Label); err != nil {
		return err
	}
	return kind.RequireText("script", p.Script)
}
