package disrupt

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/contract"
)

type Compact struct {
	Trigger string `yaml:"trigger"`
	Hold    bool   `yaml:"hold"`
	Until   string `yaml:"until"`
	MS      int    `yaml:"ms"`
}

func (c Compact) Validate() error {
	return contract.RequireNonNegative("ms", c.MS)
}
