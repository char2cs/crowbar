package codex

const (
	itemUserMessage  = "userMessage"
	itemAgentMessage = "agentMessage"
	itemReasoning    = "reasoning"
	itemCommand      = "commandExecution"
	itemFileChange   = "fileChange"
	itemMCPToolCall  = "mcpToolCall"
	itemWebSearch    = "webSearch"
	itemCollabAgent  = "collabAgentToolCall"
	itemSubAgent     = "subAgentActivity"
	itemCompaction   = "contextCompaction"

	statusInProgress  = "inProgress"
	statusCompleted   = "completed"
	statusFailed      = "failed"
	statusDeclined    = "declined"
	statusInterrupted = "interrupted"
	statusIdle        = "idle"

	scriptOpen       = "open"
	scriptInProgress = "in_progress"
	scriptPending    = "pending"
	scriptAbandoned  = "abandoned"
	scriptFail       = "fail"
	scriptError      = "error"
	scriptDone       = "done"
	scriptActive     = "active"

	phaseFinalAnswer = "final_answer"
	subAgentStarted  = "started"
	subAgentRoot     = "/root"
	collabSpawn      = "spawnAgent"
	collabWait       = "wait"
	actionRead       = "read"
	actionSearch     = "search"
	actionUnknown    = "unknown"
	changeUpdate     = "update"
	contentText      = "text"
	decisionAccept   = "accept"
	decisionDecline  = "decline"
	decisionCancel   = "cancel"
	elicitationForm  = "form"
	defaultFailure   = "the turn failed"
	childFailure     = "the subagent failed"

	defaultChunk       = 24
	defaultEveryMS     = 25
	fiveHourWindowMins = 300
	sevenDayWindowMins = 10080
	failedExitCode     = 1

	generatedOutputForm = "[%05d] build step %d of %d: ok\n"
	generatedPatchLine  = "+generated line %d of %d\n"
	generatedPatchHead  = "--- /dev/null\n+++ b/%s\n@@ -0,0 +1,%d @@\n"

	kindEdit     = "edit"
	kindRead     = "read"
	kindSearch   = "search"
	kindFetch    = "fetch"
	kindMCP      = "mcp"
	kindSubagent = "subagent"
	kindMeta     = "meta"
)
