package inquiry

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
)

type QuitStop struct {
	Message string `yaml:"message"`
}

func (q QuitStop) Validate() error {
	return contract.RequireText("message", q.Message)
}
