package deliver

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/revive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

type reviveCarrier struct {
	prompt *prompt.Prompt
}

func NewReviveCarrier(
	sending *prompt.Prompt,
) revive.Carrier[modeldelivery.Plan[*mapping.AliasDescriptor]] {
	return reviveCarrier{prompt: sending}
}

func (c reviveCarrier) Plan(
	ctx context.Context,
	record modelrecord.Record,
	providerID string,
) (
	modeldelivery.Plan[*mapping.AliasDescriptor],
	error,
) {
	return c.prompt.PlanDelivery(ctx, record.ID, providerID)
}

func (c reviveCarrier) Launch(
	ctx context.Context,
	hold lease.Hold,
	record modelrecord.Record,
	delivery modeldelivery.Plan[*mapping.AliasDescriptor],
	request revive.Request,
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
