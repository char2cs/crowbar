package gated

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/gate"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost/logstatus"
)

type statuses struct {
	gate   gate.Gate
	status logstatus.Status
}

func NewStatuses(
	through gate.Gate,
	status logstatus.Status,
) logstatus.Status {
	return &statuses{gate: through, status: status}
}

func (s *statuses) Replace(
	ctx context.Context,
	owner extension.ID,
	lines []logstatus.Line,
) error {
	return s.gate.Write(owner, func() error {
		return s.status.Replace(ctx, owner, lines)
	})
}

func (s *statuses) ReplaceFacts(
	ctx context.Context,
	owner extension.ID,
	facts logstatus.Facts,
) error {
	return s.gate.Write(owner, func() error {
		return s.status.ReplaceFacts(ctx, owner, facts)
	})
}
