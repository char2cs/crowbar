package transcript

type SubagentUsage struct {
	Tokens     int64 `json:"tokens,omitempty"`
	ToolUses   int64 `json:"toolUses,omitempty"`
	DurationMs int64 `json:"durationMs,omitempty"`
}
