package transcript

import (
	"encoding/json"
)

type Ask struct {
	AskID              string          `json:"askId"`
	Event              string          `json:"event"`
	Kind               string          `json:"kind,omitempty"`
	PromptID           string          `json:"promptId,omitempty"`
	ToolID             string          `json:"toolId,omitempty"`
	ToolName           string          `json:"toolName,omitempty"`
	Title              string          `json:"title,omitempty"`
	Question           string          `json:"question,omitempty"`
	Mode               string          `json:"mode,omitempty"`
	Multi              bool            `json:"multi,omitempty"`
	Options            json.RawMessage `json:"options,omitempty"`
	Questions          json.RawMessage `json:"questions,omitempty"`
	Schema             json.RawMessage `json:"schema,omitempty"`
	Detail             string          `json:"detail,omitempty"`
	ToolTarget         string          `json:"toolTarget,omitempty"`
	ToolInput          json.RawMessage `json:"toolInput,omitempty"`
	ToolInputTruncated bool            `json:"toolInputTruncated,omitempty"`
	MCPServer          string          `json:"mcpServer,omitempty"`
	InputKey           string          `json:"inputKey,omitempty"`
	Answerable         bool            `json:"answerable"`
}
