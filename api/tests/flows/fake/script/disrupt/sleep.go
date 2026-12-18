package disrupt

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
)

type Sleep struct {
	MS int `yaml:"ms"`
}

func (s Sleep) Validate() error {
	return contract.RequireNonNegative("ms", s.MS)
}
