package wire

const (
	jsonRPCVersion = "2.0"
	UserAgent      = "crowbar-fake-codex"

	CodeInvalidParams = -32602
	CodeNoRollout     = -32600

	MethodInitialize     = "initialize"
	MethodThreadStart    = "thread/start"
	MethodThreadResume   = "thread/resume"
	MethodTurnStart      = "turn/start"
	MethodTurnInterrupt  = "turn/interrupt"
	MethodCompactStart   = "thread/compact/start"
	NotifyThreadStarted  = "thread/started"
	NotifyThreadStatus   = "thread/status/changed"
	NotifyTurnStarted    = "turn/started"
	NotifyTurnCompleted  = "turn/completed"
	NotifyItemStarted    = "item/started"
	NotifyItemCompleted  = "item/completed"
	NotifyMessageDelta   = "item/agentMessage/delta"
	NotifyReasoningPart  = "item/reasoning/summaryPartAdded"
	NotifyReasoningDelta = "item/reasoning/summaryTextDelta"
	NotifyOutputDelta    = "item/commandExecution/outputDelta"
	NotifyPlan           = "turn/plan/updated"
	NotifyDiff           = "turn/diff/updated"
	NotifyTokenUsage     = "thread/tokenUsage/updated"
	NotifyRateLimits     = "account/rateLimits/updated"
	AskCommand           = "item/commandExecution/requestApproval"
	AskFileChange        = "item/fileChange/requestApproval"
	AskElicitation       = "mcpServer/elicitation/request"
)
