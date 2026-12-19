package swap

import (
	"context"
	"fmt"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

func (s *Swapper) deliveryLaunch(
	record threadrecord.Record,
	staged string,
) (
	providerID string,
	launches bool,
	err error,
) {
	live, isLive := s.deps.Runners.ByThread(record.ID)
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
		return "", false, fmt.Errorf("prompt: send: revive: %w", refusal.ErrProviderUnknown)
	}
	return record.ProviderID, true, nil
}

func (s *Swapper) launchForDelivery(
	ctx context.Context,
	held *hold.Hold,
	record threadrecord.Record,
	requestID string,
	text string,
	providerID string,
	selection *modelselection.Chat,
) (
	submission.Submission,
	error,
) {
	threadID := record.ID
	defer s.deps.Phases.Enter(ctx, threadID, s.deps.Replacements.ReplacementPhase(threadID))()
	planned, err := s.deps.Reviver.Plan(ctx, threadID, providerID)
	if err != nil {
		return submission.Submission{}, err
	}
	return s.deps.Reviver.Launch(ctx, held, record, requestID, text, selection, planned)
}
