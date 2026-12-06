package script

type Elicit struct {
	Message   string         `yaml:"message"`
	MCPServer string         `yaml:"mcp_server"`
	Mode      string         `yaml:"mode"`
	Schema    map[string]any `yaml:"schema"`
}

func (e Elicit) Validate() error {
	return requireText("message", e.Message)
}
