package reviver

import (
	"context"
	"fmt"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
)

type reviving struct {
	deps Deps
}

func New(
	deps Deps,
) Reviver {
	return &reviving{deps: deps}
}

func (r *reviving) Plan(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	modeldelivery.Plan[*mapping.AliasDescriptor],
	error,
) {
	if err := r.deps.RequireEnabled(ctx, providerID); err != nil {
		return modeldelivery.Plan[*mapping.AliasDescriptor]{}, err
	}
	if err := r.deps.RequireNotBusy(ctx, threadID); err != nil {
		return modeldelivery.Plan[*mapping.AliasDescriptor]{}, err
	}
	target, err := r.deps.Target(ctx, threadID, providerID)
	if err != nil {
		return modeldelivery.Plan[*mapping.AliasDescriptor]{}, fmt.Errorf("prompt: send: resolve descriptor: %w", err)
	}
	live, _ := r.deps.ByThread(threadID)
	return r.deps.Resolve(ctx, threadID, providerID, live, target.Descriptor)
}

func (r *reviving) Launch(
	ctx context.Context,
	held lease.Hold,
	record modelrecord.Record,
	requestID string,
	text string,
	selection *modelselection.Chat,
	planned modeldelivery.Plan[*mapping.AliasDescriptor],
) (
	submission.Submission,
	error,
) {
	planned.Selection = selection
	sending := submission.Request[*mapping.AliasDescriptor]{
		Record: record, ID: requestID, Text: text,
		Target: submission.Target[*mapping.AliasDescriptor]{Descriptor: planned.Descriptor},
	}
	lead, err := r.deps.Lead(ctx, sending)
	if err != nil {
		return submission.Submission{}, err
	}
	sending.Lead = lead
	return r.deps.Launch(ctx, held, sending, planned)
}
