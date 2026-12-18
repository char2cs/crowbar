package utter

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
)

type Diff struct {
	Text string `yaml:"text"`
}

func (d Diff) Validate() error {
	return contract.RequireText("text", d.Text)
}
