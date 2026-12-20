package sender

import (
	"context"
	"fmt"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	modelsubmission "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

func (s *Sender) deliver(
	ctx context.Context,
	held *lease.Hold,
	record modelrecord.Record,
	requestID string,
	text string,
) (
	modelsubmission.Submission,
	error,
) {
	live, ok := s.deps.ByThread(record.ID)
	if !ok {
		return modelsubmission.Submission{}, modelsubmission.ErrSessionUnavailable
	}
	target, err := s.deps.Target(ctx, record.ID, live.ProviderID)
	if err != nil {
		return modelsubmission.Submission{}, fmt.Errorf("prompt: send: resolve descriptor: %w", err)
	}
	sending := Request{Record: record, ID: requestID, Text: text, Live: live, Target: target}
	if submission, handled, err := s.deps.SendTyped(ctx, sending); handled {
		return submission, err
	}
	if err := s.deps.RequireIdle(ctx, record.ID, live.ID); err != nil {
		return modelsubmission.Submission{}, err
	}
	if err := s.deps.RequireNoPending(ctx, record.ID); err != nil {
		return modelsubmission.Submission{}, err
	}
	if submission, handled, err := s.deps.SendRelay(ctx, sending); handled {
		return submission, err
	}
	planned, err := s.deps.Resolve(ctx, record.ID, live.ProviderID, live, target.Descriptor)
	if err != nil {
		return modelsubmission.Submission{}, err
	}
	return s.deps.Launch(ctx, held, sending, planned)
}
