package relocation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move/command"
)

type Deps struct {
	Request command.Request
	Cancel  interface {
		Cancel(ctx context.Context, threadID, reason string) error
	}
	Thread interface {
		ApplyMove(ctx context.Context, id, requestID, note string) error
		FailMove(ctx context.Context, id, requestID, reason string) error
	}
}
