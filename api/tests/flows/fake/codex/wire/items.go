package wire

const (
	ItemUserMessage  = "userMessage"
	ItemAgentMessage = "agentMessage"
	ItemReasoning    = "reasoning"
	ItemCommand      = "commandExecution"
	ItemFileChange   = "fileChange"
	ItemMCPToolCall  = "mcpToolCall"
	ItemWebSearch    = "webSearch"
	ItemCollabAgent  = "collabAgentToolCall"
	ItemSubAgent     = "subAgentActivity"
	ItemCompaction   = "contextCompaction"

	StatusInProgress  = "inProgress"
	StatusCompleted   = "completed"
	StatusFailed      = "failed"
	StatusDeclined    = "declined"
	StatusInterrupted = "interrupted"
	StatusIdle        = "idle"

	ScriptOpen       = "open"
	ScriptInProgress = "in_progress"
	ScriptPending    = "pending"
	ScriptAbandoned  = "abandoned"
	ScriptFail       = "fail"
	ScriptError      = "error"
	ScriptDone       = "done"
	ScriptActive     = "active"

	PhaseFinalAnswer = "final_answer"
	SubAgentStarted  = "started"
	SubAgentRoot     = "/root"
	CollabSpawn      = "spawnAgent"
	CollabWait       = "wait"
	ActionRead       = "read"
	ActionSearch     = "search"
	ActionUnknown    = "unknown"
	ChangeUpdate     = "update"
	ContentText      = "text"
	DecisionAccept   = "accept"
	DecisionDecline  = "decline"
	DecisionCancel   = "cancel"
	ElicitationForm  = "form"
	DefaultFailure   = "the turn failed"
	ChildFailure     = "the subagent failed"

	DefaultChunk       = 24
	DefaultEveryMS     = 25
	FiveHourWindowMins = 300
	SevenDayWindowMins = 10080
	FailedExitCode     = 1

	GeneratedOutputForm = "[%05d] build step %d of %d: ok\n"
	GeneratedPatchLine  = "+generated line %d of %d\n"
	GeneratedPatchHead  = "--- /dev/null\n+++ b/%s\n@@ -0,0 +1,%d @@\n"

	KindEdit     = "edit"
	KindRead     = "read"
	KindSearch   = "search"
	KindFetch    = "fetch"
	KindMCP      = "mcp"
	KindSubagent = "subagent"
	KindMeta     = "meta"
)
