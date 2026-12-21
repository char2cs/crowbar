package submission

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
)

var (
	ErrBusy               = fmt.Errorf("%w", problem.New(problem.ChatBusy, "prompt: thread is busy"))
	ErrMoving             = fmt.Errorf("%w", problem.New(problem.ChatBusy, "This chat is moving to its new folder; send again in a moment"))
	ErrRequestIDConflict  = fmt.Errorf("%w", problem.New(problem.RequestIDConflict, "prompt: client request id was already used for a different prompt"))
	ErrOutcomeUnknown     = fmt.Errorf("%w", problem.New(problem.RequestOutcomeUncertain, "prompt: prior prompt delivery outcome is uncertain; inspect the chat before retrying with a new request id"))
	ErrWithProvider       = fmt.Errorf("%w", problem.New(problem.PromptWithProvider, "the prompt is already with its provider"))
	ErrSessionLost        = fmt.Errorf("%w", problem.New(problem.SessionLost, "prompt: the provider no longer has this chat's session"))
	ErrSpawnRefused       = fmt.Errorf("%w", problem.New(problem.SessionLost, "prompt: the provider refused the session this chat resumes"))
	ErrUnsupported        = fmt.Errorf("%w", problem.New(problem.PromptSubmitUnsupported, "prompt: provider does not support prompt submission"))
	ErrSessionUnavailable = fmt.Errorf("%w", problem.New(problem.LiveTUIRequired, "prompt: thread has no live provider TUI for prompt submission"))
	ErrProviderUnknown    = fmt.Errorf("%w", problem.New(problem.NotFound, "prompt: this thread no longer records which provider it ran"))
	ErrNotTypeable        = fmt.Errorf("%w", problem.New(problem.Conflict, "prompt: the thread is not idle for typing"))
)

func Uncertain(
	ctx context.Context,
	stage string,
	cause error,
) error {
	attrs := []any{"stage", stage}
	if cause != nil {
		attrs = append(attrs, "err", cause)
	}
	slog.ErrorContext(ctx, "prompt: delivery outcome is uncertain", attrs...)
	return ErrOutcomeUnknown
}
