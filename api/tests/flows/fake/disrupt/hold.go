package disrupt

import "github.com/char2cs/crowbar/api/tests/flows/fake/contract"

type Hold struct {
	Until string `yaml:"until"`
}

func (h Hold) Validate() error {
	return contract.RequireText("until", h.Until)
}
