package disrupt

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
)

type Release struct {
	Shells []string `yaml:"shells"`
}

func (r Release) Validate() error {
	if len(r.Shells) == 0 {
		return contract.RequireText("shells", "")
	}
	return nil
}
