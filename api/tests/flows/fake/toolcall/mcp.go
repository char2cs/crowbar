package toolcall

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/contract"
)

type MCP struct {
	Tool string         `yaml:"tool"`
	Args map[string]any `yaml:"args"`
	Page string         `yaml:"page"`
	Show *bool          `yaml:"show"`
}

func (m MCP) Validate() error {
	return contract.RequireText("tool", m.Tool)
}

func (m MCP) Shown() bool {
	return m.Show == nil || *m.Show
}
