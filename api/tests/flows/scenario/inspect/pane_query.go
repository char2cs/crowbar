package inspect

import "github.com/char2cs/crowbar/api/tests/flows/scenario/kind"

type PaneQuery struct {
	Label  string `yaml:"label"`
	Expect string `yaml:"expect"`
}

func (p *PaneQuery) Validate() error {
	return kind.RequireText("label", p.Label)
}
