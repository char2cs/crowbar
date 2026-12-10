package prompt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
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
	held *thread.LiveHold,
	record thread.Record,
	requestID string,
	text string,
	selection *model.ChatSelection,
	planned Delivery,
) (
	model.AgentPromptSubmission,
	error,
) {
	planned.selection = selection
	return p.launchCarrying(ctx, held, request{record: record, id: requestID, text: text}, planned)
}
