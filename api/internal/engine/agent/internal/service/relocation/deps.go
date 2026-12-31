package relocation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move/command"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/placement"
)

type Deps struct {
	Names   placement.Names
	Request command.Request
	Cancel  interface {
		Cancel(ctx context.Context, threadID, reason string) error
	}
	Thread interface {
		ApplyMove(ctx context.Context, id, requestID, note string) error
		FailMove(ctx context.Context, id, requestID, reason string) error
	}
}
