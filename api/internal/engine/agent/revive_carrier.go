package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/delivery"
	threadhold "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type reviveCarrier struct {
	prompt *prompt.Prompt
}

func (c reviveCarrier) Plan(
	ctx context.Context,
	record threadrecord.Record,
	providerID string,
) (
	delivery.Plan,
	error,
) {
	return c.prompt.PlanDelivery(ctx, record.ID, providerID)
}

func (c reviveCarrier) Launch(
	ctx context.Context,
	hold *threadhold.Hold,
	record threadrecord.Record,
	delivery delivery.Plan,
	request lifecycle.ReviveRequest,
) (
	submission.Submission,
	error,
) {
	return c.prompt.LaunchDelivery(
		ctx, hold, record, request.RequestID, request.Text, chatSelection(request.Selection), delivery,
	)
}

func chatSelection(
	selection *modelselection.Selection,
) *modelselection.Chat {
	if selection == nil {
		return nil
	}
	return &modelselection.Chat{Model: selection.Model, Effort: selection.Effort}
}
