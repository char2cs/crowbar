package inquiry

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
)

type Ask struct {
	Message     string           `yaml:"message"`
	ToolName    string           `yaml:"tool_name"`
	ToolTarget  string           `yaml:"tool_target"`
	ToolInput   map[string]any   `yaml:"tool_input"`
	MCPServer   string           `yaml:"mcp_server"`
	Suggestions []map[string]any `yaml:"suggestions"`
	Questions   []map[string]any `yaml:"questions"`
	Parallel    int              `yaml:"parallel"`
}

func (a Ask) Validate() error {
	return contract.RequireNonNegative("parallel", a.Parallel)
}
