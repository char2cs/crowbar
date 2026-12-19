package send

import (
	"context"
	"fmt"

	modelsubmission "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/request"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

func (s *Sender) deliver(
	ctx context.Context,
	held *hold.Hold,
	record threadrecord.Record,
	requestID string,
	text string,
) (
	modelsubmission.Submission,
	error,
) {
	live, ok := s.deps.Runners.ByThread(record.ID)
	if !ok {
		return modelsubmission.Submission{}, refusal.ErrSessionUnavailable
	}
	target, err := s.deps.Agents.Resolve(ctx, record.ID, live.ProviderID)
	if err != nil {
		return modelsubmission.Submission{}, fmt.Errorf("prompt: send: resolve descriptor: %w", err)
	}
	sending := request.Request{Record: record, ID: requestID, Text: text, Live: live, Target: target}
	if submission, handled, err := s.deps.Typed.Send(ctx, sending); handled {
		return submission, err
	}
	if err := s.deps.Guard.RequireIdle(ctx, record.ID, live.ID); err != nil {
		return modelsubmission.Submission{}, err
	}
	if err := s.deps.Guard.RequireNoPending(ctx, record.ID); err != nil {
		return modelsubmission.Submission{}, err
	}
	if submission, handled, err := s.deps.Relay.Send(ctx, sending); handled {
		return submission, err
	}
	planned, err := s.deps.Resolver.Resolve(ctx, record.ID, live.ProviderID, live, target.Descriptor)
	if err != nil {
		return modelsubmission.Submission{}, err
	}
	return s.deps.Carrier.Launch(ctx, held, sending, planned)
}
