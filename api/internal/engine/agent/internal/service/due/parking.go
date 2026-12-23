package due

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	threadport "github.com/char2cs/crowbar/api/internal/engine/agent/port/thread"
)

const (
	saveKind     = operation.Kind("thread.save")
	parkedLabel  = "Save chat"
	parkedReason = "Crowbar stopped saving this chat's changes until it restarts"
)

type parking struct {
	operations threadport.Parked
}

func (p parking) Parked(
	ctx context.Context,
	threadID string,
	cause error,
) {
	if threadID == "" {
		slog.ErrorContext(ctx, "agent: delivery parked", "thread", threadID, "cause", cause)
		return
	}
	reason := &problem.Error{Code: problem.Unavailable, Message: parkedReason, Err: cause}
	err := p.operations.Fail(context.WithoutCancel(ctx), saveKind, parkedLabel, thread.ID(threadID), reason)
	if err != nil {
		slog.ErrorContext(ctx, "agent: record a parked delivery", "thread", threadID, "cause", cause, "err", err)
	}
}

func (p parking) Failing(
	ctx context.Context,
) (
	ids []string,
	err error,
) {
	failing, err := p.operations.Failing(ctx, saveKind)
	if err != nil {
		return nil, fmt.Errorf("agent: parked reports: list: %w", err)
	}
	ids = make([]string, 0, len(failing))
	for _, id := range failing {
		ids = append(ids, string(id))
	}
	return ids, nil
}

func (p parking) Restarted(
	ctx context.Context,
	threadID string,
) error {
	if err := p.operations.Dismiss(ctx, saveKind, thread.ID(threadID)); err != nil {
		return fmt.Errorf("agent: parked reports: clear %s: %w", threadID, err)
	}
	return nil
}
