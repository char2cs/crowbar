package utter

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
)

type Text struct {
	Text      string `yaml:"text"`
	Chunk     int    `yaml:"chunk"`
	EveryMS   int    `yaml:"every_ms"`
	MessageID string `yaml:"message_id"`
	Phase     string `yaml:"phase"`
	Stream    *bool  `yaml:"stream"`
	Complete  *bool  `yaml:"complete"`
}

func (t Text) Validate() error {
	return contract.RequireText("text", t.Text)
}

func (t Text) Streams() bool {
	return t.Stream == nil || *t.Stream
}

func (t Text) Completes() bool {
	return t.Complete == nil || *t.Complete
}
