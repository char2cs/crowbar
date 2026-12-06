package codex

const (
	jsonRPCVersion = "2.0"
	userAgent      = "crowbar-fake-codex"

	codeInvalidParams = -32602
	codeNoRollout     = -32600

	methodInitialize     = "initialize"
	methodThreadStart    = "thread/start"
	methodThreadResume   = "thread/resume"
	methodTurnStart      = "turn/start"
	methodTurnInterrupt  = "turn/interrupt"
	methodCompactStart   = "thread/compact/start"
	notifyThreadStarted  = "thread/started"
	notifyThreadStatus   = "thread/status/changed"
	notifyTurnStarted    = "turn/started"
	notifyTurnCompleted  = "turn/completed"
	notifyItemStarted    = "item/started"
	notifyItemCompleted  = "item/completed"
	notifyMessageDelta   = "item/agentMessage/delta"
	notifyReasoningPart  = "item/reasoning/summaryPartAdded"
	notifyReasoningDelta = "item/reasoning/summaryTextDelta"
	notifyOutputDelta    = "item/commandExecution/outputDelta"
	notifyPlan           = "turn/plan/updated"
	notifyDiff           = "turn/diff/updated"
	notifyTokenUsage     = "thread/tokenUsage/updated"
	notifyRateLimits     = "account/rateLimits/updated"
	askCommand           = "item/commandExecution/requestApproval"
	askFileChange        = "item/fileChange/requestApproval"
	askElicitation       = "mcpServer/elicitation/request"
)
