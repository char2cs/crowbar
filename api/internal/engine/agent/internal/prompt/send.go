package prompt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

func (p *Prompt) Send(
	ctx context.Context,
	threadID string,
	text string,
	clientRequestID string,
) (
	submission.Submission,
	error,
) {
	return p.sender.Send(ctx, threadID, text, clientRequestID)
}

func (p *Prompt) PlanDelivery(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	modeldelivery.Plan[*mapping.AliasDescriptor],
	error,
) {
	return p.reviver.Plan(ctx, threadID, providerID)
}

func (p *Prompt) LaunchDelivery(
	ctx context.Context,
	held lease.Hold,
	current record.Record,
	requestID string,
	text string,
	chosen *selection.Chat,
	planned modeldelivery.Plan[*mapping.AliasDescriptor],
) (
	submission.Submission,
	error,
) {
	return p.reviver.Launch(ctx, held, current, requestID, text, chosen, planned)
}
