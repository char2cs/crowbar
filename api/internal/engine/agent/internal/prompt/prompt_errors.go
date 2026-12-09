package prompt

import "github.com/char2cs/crowbar/api/internal/domain/problem"

var (
	ErrBusy               = problem.New(problem.ChatBusy, "prompt: thread is busy")
	ErrMoving             = problem.New(problem.ChatBusy, "This chat is moving to its new folder; send again in a moment")
	ErrRequestIDConflict  = problem.New(problem.RequestIDConflict, "prompt: client request id was already used for a different prompt")
	ErrOutcomeUnknown     = problem.New(problem.RequestOutcomeUncertain, "prompt: prior prompt delivery outcome is uncertain; inspect the chat before retrying with a new request id")
	ErrWithProvider       = problem.New(problem.PromptWithProvider, "the prompt is already with its provider")
	ErrSessionLost        = problem.New(problem.SessionLost, "prompt: the provider no longer has this chat's session")
	ErrSpawnRefused       = problem.New(problem.SessionLost, "prompt: the provider refused the session this chat resumes")
	ErrUnsupported        = problem.New(problem.PromptSubmitUnsupported, "prompt: provider does not support prompt submission")
	ErrSessionUnavailable = problem.New(problem.LiveTUIRequired, "prompt: thread has no live provider TUI for prompt submission")
	ErrProviderUnknown    = problem.New(problem.NotFound, "prompt: this thread no longer records which provider it ran")
	ErrNotTypeable        = problem.New(problem.Conflict, "prompt: the thread is not idle for typing")
)
