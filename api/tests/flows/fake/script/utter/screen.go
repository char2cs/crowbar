package utter

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
)

type Screen struct {
	Text  string `yaml:"text"`
	Wait  bool   `yaml:"wait"`
	After string `yaml:"after"`
}

func (s Screen) Validate() error {
	return contract.RequireText("text", s.Text)
}
