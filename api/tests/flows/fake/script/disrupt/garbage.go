package disrupt

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
)

type Garbage struct {
	Event string `yaml:"event"`
	Raw   string `yaml:"raw"`
}

func (g Garbage) Validate() error {
	return contract.RequireText("event", g.Event)
}
