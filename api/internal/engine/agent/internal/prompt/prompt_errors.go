package prompt

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

var (
	ErrBusy               = fmt.Errorf("%w", model.NewProblem(model.ProblemChatBusy, "prompt: thread is busy"))
	ErrMoving             = fmt.Errorf("%w", model.NewProblem(model.ProblemChatBusy, "This chat is moving to its new folder; send again in a moment"))
	ErrRequestIDConflict  = fmt.Errorf("%w", model.NewProblem(model.ProblemRequestIDConflict, "prompt: client request id was already used for a different prompt"))
	ErrOutcomeUnknown     = fmt.Errorf("%w", model.NewProblem(model.ProblemRequestOutcomeUncertain, "prompt: prior prompt delivery outcome is uncertain; inspect the chat before retrying with a new request id"))
	ErrWithProvider       = fmt.Errorf("%w", model.NewProblem(model.ProblemPromptWithProvider, "the prompt is already with its provider"))
	ErrSessionLost        = fmt.Errorf("%w", model.NewProblem(model.ProblemSessionLost, "prompt: the provider no longer has this chat's session"))
	ErrSpawnRefused       = fmt.Errorf("%w", model.NewProblem(model.ProblemSessionLost, "prompt: the provider refused the session this chat resumes"))
	ErrUnsupported        = fmt.Errorf("%w", model.NewProblem(model.ProblemPromptSubmitUnsupported, "prompt: provider does not support prompt submission"))
	ErrSessionUnavailable = fmt.Errorf("%w", model.NewProblem(model.ProblemLiveTUIRequired, "prompt: thread has no live provider TUI for prompt submission"))
	ErrProviderUnknown    = fmt.Errorf("%w", model.NewProblem(model.ProblemNotFound, "prompt: this thread no longer records which provider it ran"))
	ErrNotTypeable        = fmt.Errorf("%w", model.NewProblem(model.ProblemConflict, "prompt: the thread is not idle for typing"))
)
