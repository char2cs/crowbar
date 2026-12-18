package inquiry

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
)

type Elicit struct {
	Message   string         `yaml:"message"`
	MCPServer string         `yaml:"mcp_server"`
	Mode      string         `yaml:"mode"`
	Schema    map[string]any `yaml:"schema"`
}

func (e Elicit) Validate() error {
	return contract.RequireText("message", e.Message)
}
