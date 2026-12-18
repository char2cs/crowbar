package prompt

import (
	"context"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

func (p *Prompt) PlanDelivery(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	Delivery,
	error,
) {
	return p.planCarrying(ctx, threadID, providerID)
}

func (p *Prompt) LaunchDelivery(
	ctx context.Context,
	held *hold.Hold,
	record threadrecord.Record,
	requestID string,
	text string,
	selection *modelselection.Chat,
	planned Delivery,
) (
	submission.Submission,
	error,
) {
	planned.selection = selection
	return p.launchCarrying(ctx, held, request{record: record, id: requestID, text: text}, planned)
}
