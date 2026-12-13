package agent

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	saveKind     operation.Kind = "thread.save"
	parkedWhat                  = "chat"
	parkedLabel                 = "Save " + parkedWhat
	parkedReason                = "Crowbar stopped saving this " + parkedWhat + "'s changes until it restarts"
)

type ParkedReports struct {
	operations port.ParkedOperations
}

func NewParkedReports(
	operations port.ParkedOperations,
) *ParkedReports {
	return &ParkedReports{operations: operations}
}

func (p *ParkedReports) Parked(
	ctx context.Context,
	threadID string,
	cause error,
) {
	if threadID == "" {
		slog.ErrorContext(ctx, "agent: delivery parked", "what", parkedWhat, "cause", cause)
		return
	}
	reason := &problem.Error{Code: problem.Unavailable, Message: parkedReason, Err: cause}
	err := p.operations.Fail(context.WithoutCancel(ctx), saveKind, parkedLabel, domain.ThreadID(threadID), reason)
	if err != nil {
		slog.ErrorContext(ctx, "agent: record a parked delivery", "thread", threadID, "cause", cause, "err", fmt.Errorf("parked: %w", err))
	}
}

func (p *ParkedReports) Restarted(
	ctx context.Context,
	threadID string,
) error {
	if err := p.operations.Dismiss(ctx, saveKind, domain.ThreadID(threadID)); err != nil {
		return fmt.Errorf("agent: parked reports: clear %s: %w", threadID, err)
	}
	return nil
}
