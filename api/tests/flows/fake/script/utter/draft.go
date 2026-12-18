package utter

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
)

type Draft struct {
	Text      string `yaml:"text"`
	CaretHome bool   `yaml:"caret_home"`
}

func (d Draft) Validate() error {
	return contract.RequireText("text", d.Text)
}
