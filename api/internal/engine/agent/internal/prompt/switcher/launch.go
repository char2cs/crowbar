package switcher

import (
	"context"
	"fmt"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

func (s *switching) deliveryLaunch(
	record modelrecord.Record,
	staged string,
) (
	providerID string,
	launches bool,
	err error,
) {
	live, isLive := s.deps.ByThread(record.ID)
	current := record.ProviderID
	if isLive {
		current = live.ProviderID
	}
	if staged != "" && staged != current {
		return staged, true, nil
	}
	if isLive {
		return "", false, nil
	}
	if record.ProviderID == "" {
		return "", false, fmt.Errorf("prompt: send: revive: %w", submission.ErrProviderUnknown)
	}
	return record.ProviderID, true, nil
}

func (s *switching) launchForDelivery(
	ctx context.Context,
	held *lease.Hold,
	record modelrecord.Record,
	requestID string,
	text string,
	providerID string,
	selection *modelselection.Chat,
) (
	submission.Submission,
	error,
) {
	threadID := record.ID
	defer s.deps.Enter(ctx, threadID, s.deps.ReplacementPhase(threadID))()
	planned, err := s.deps.Plan(ctx, threadID, providerID)
	if err != nil {
		return submission.Submission{}, err
	}
	return s.deps.Launch(ctx, held, record, requestID, text, selection, planned)
}
