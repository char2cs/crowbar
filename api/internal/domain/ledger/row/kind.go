package row

type Kind string

const (
	KindUserMessage   Kind = "user_message"
	KindTurnStarted   Kind = "turn_started"
	KindPromptSettled Kind = "prompt_settled"
	KindSessionBound  Kind = "session_bound"
	KindSessionLost   Kind = "session_lost"
	KindMarker        Kind = "marker"
	KindRunnerStarted Kind = "runner_started"
	KindRunnerExited  Kind = "runner_exited"
	KindTurnEnded     Kind = "turn_ended"
	KindTurnFailed    Kind = "turn_failed"
	KindAssistantText Kind = "assistant_text"
	KindReasoning     Kind = "reasoning"
	KindToolCall      Kind = "tool_call"
	KindAsk           Kind = "ask"
	KindAskResolved   Kind = "ask_resolved"
	KindSubagent      Kind = "subagent"
	KindPlan          Kind = "plan"
	KindMove          Kind = "move"
	KindShell         Kind = "shell"
	KindPromptQueued  Kind = "prompt_queued"
	KindQueue         Kind = "queue"
)
