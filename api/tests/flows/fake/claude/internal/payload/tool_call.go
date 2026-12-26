package payload

const (
	mcpServerSource  = "dynamic"
	keyToolName      = "tool_name"
	keyToolInput     = "tool_input"
	keyToolUseID     = "tool_use_id"
	keyMCPServer     = "mcp_server"
	keyMCPServerName = "name"
	keyMCPSource     = "source"
)

type ToolCall struct {
	ID        string
	Name      string
	Input     Payload
	MCPServer string
	Scope     Scope
}

func (c ToolCall) Fields() Payload {
	fields := Payload{keyToolName: c.Name, keyToolInput: c.inputOrEmpty(), keyToolUseID: c.ID}
	if c.MCPServer != "" {
		fields[keyMCPServer] = Payload{keyMCPServerName: c.MCPServer, keyMCPSource: mcpServerSource}
	}
	return c.Scope.Stamp(fields)
}

func (c ToolCall) inputOrEmpty() Payload {
	if c.Input == nil {
		return Payload{}
	}
	return c.Input
}
