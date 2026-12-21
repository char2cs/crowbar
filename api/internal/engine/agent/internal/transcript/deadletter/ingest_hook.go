package deadletter

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var (
	ErrUnknownRunner       = fmt.Errorf("transcript: unknown runner: %w", problem.ErrNotFound)
	ErrUnmappable          = fmt.Errorf("transcript: unmappable hook: %w", problem.ErrUnprocessable)
	ErrForeignConversation = errors.New("transcript: hook does not describe this CLI's own conversation")
	ErrHookVariantMismatch = errors.New("transcript: hook is of another variant of this CLI")
)

type IngestHook interface {
	Refusals(
		ctx context.Context,
	) (
		int,
		error,
	)
	Hook(
		ctx context.Context,
		runnerID string,
		provider string,
		event string,
		raw []byte,
		channel model.Channel,
	) (
		IngestReply,
		error,
	)
	Dispatch(
		ctx context.Context,
		call deadletterCall,
		runner model.Runner,
		agent port.HookAgent,
		channel model.Channel,
	) (
		reply IngestReply,
		err error,
	)
}
