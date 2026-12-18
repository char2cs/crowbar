package rpc

const (
	JsonRPCVersion = "2.0"

	MethodCapabilities  = "client.capabilities"
	MethodModelOptions  = "model.options"
	MethodSessionCreate = "session.create"
	MethodSessionResume = "session.resume"
	MethodPromptSubmit  = "prompt.submit"
	MethodInterrupt     = "session.interrupt"
	MethodEvent         = "event"
	MethodApproval      = "approval"
	MethodClarify       = "clarify"
	MethodSecret        = "secret"

	EventAgentStep        = "agent.step"
	EventMessageStart     = "message.start"
	EventMessageDelta     = "message.delta"
	EventMessageInterim   = "message.interim"
	EventMessageComplete  = "message.complete"
	EventReasoningDelta   = "reasoning.delta"
	EventToolStart        = "tool.start"
	EventToolComplete     = "tool.complete"
	EventSubagentStart    = "subagent.start"
	EventSubagentComplete = "subagent.complete"
	EventSessionUsage     = "session.usage"

	StatusComplete    = "complete"
	StatusInterrupted = "interrupted"
	StatusError       = "error"
	StatusSubagent    = "completed"

	CodeSessionRefused = 4001
	CodeInvalidParams  = -32602
	CodeMethodMissing  = -32601
	CodeBusy           = -32000

	ReasonPolicyConflict = "acp_mcp_policy_conflict"
	ReasonStale          = "stale_generation"
	ReasonBusy           = "session_busy"

	FakeProvider = "fake"
	FakeModel    = "fake-model"

	EditorServerPrefix = "mcp__editor_"
	ToolSeparator      = "__"
	HashBytes          = 4
	McpProtocolVersion = "2025-06-18"
	McpClientName      = "hermes-fake"
	McpClientVersion   = "0"

	BackgroundStarted = `{"output": "Background process started", "session_id": "%s"}`
	BackgroundKilled  = `{"status": "killed", "session_id": "%s"}`
	WatchPatterns     = `, "watch_patterns": []`
	ShellKindMonitor  = "monitor"
)
