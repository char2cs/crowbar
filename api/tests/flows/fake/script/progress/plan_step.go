package progress

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
)

type PlanStep struct {
	ID     string `yaml:"id"`
	Text   string `yaml:"text"`
	Detail string `yaml:"detail"`
	Status string `yaml:"status"`
}

func (p PlanStep) Validate() error {
	return contract.RequireText("id", p.ID)
}
