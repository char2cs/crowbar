package utter

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
)

type Post struct {
	Event string         `yaml:"event"`
	Body  map[string]any `yaml:"body"`
	Reply int            `yaml:"reply"`
	Turn  bool           `yaml:"turn"`
}

func (p Post) Validate() error {
	if err := contract.RequireNonNegative("reply", p.Reply); err != nil {
		return err
	}
	return contract.RequireText("event", p.Event)
}
