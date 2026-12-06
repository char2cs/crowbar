package hermesfake

const (
	jsonRPCVersion = "2.0"

	methodCapabilities  = "client.capabilities"
	methodModelOptions  = "model.options"
	methodSessionCreate = "session.create"
	methodSessionResume = "session.resume"
	methodPromptSubmit  = "prompt.submit"
	methodInterrupt     = "session.interrupt"
	methodEvent         = "event"
	methodApproval      = "approval"
	methodClarify       = "clarify"
	methodSecret        = "secret"

	eventAgentStep        = "agent.step"
	eventMessageStart     = "message.start"
	eventMessageDelta     = "message.delta"
	eventMessageInterim   = "message.interim"
	eventMessageComplete  = "message.complete"
	eventReasoningDelta   = "reasoning.delta"
	eventToolStart        = "tool.start"
	eventToolComplete     = "tool.complete"
	eventSubagentStart    = "subagent.start"
	eventSubagentComplete = "subagent.complete"
	eventSessionUsage     = "session.usage"

	statusComplete    = "complete"
	statusInterrupted = "interrupted"
	statusError       = "error"
	statusSubagent    = "completed"

	codeSessionRefused = 4001
	codeInvalidParams  = -32602
	codeMethodMissing  = -32601
	codeBusy           = -32000

	reasonPolicyConflict = "acp_mcp_policy_conflict"
	reasonStale          = "stale_generation"
	reasonBusy           = "session_busy"

	fakeProvider = "fake"
	fakeModel    = "fake-model"

	editorServerPrefix = "mcp__editor_"
	toolSeparator      = "__"
	hashBytes          = 4
	mcpProtocolVersion = "2025-06-18"
	mcpClientName      = "hermes-fake"
	mcpClientVersion   = "0"

	backgroundStarted = `{"output": "Background process started", "session_id": "%s"}`
	backgroundKilled  = `{"status": "killed", "session_id": "%s"}`
	watchPatterns     = `, "watch_patterns": []`
	shellKindMonitor  = "monitor"
)
