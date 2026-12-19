package restart

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/store"
)

type Restarter struct {
	records store.Records
	plans   capability.RestartPlans
}

func New(
	records store.Records,
	plans capability.RestartPlans,
) *Restarter {
	return &Restarter{records: records, plans: plans}
}

func (r *Restarter) Require(
	ctx context.Context,
	threadID string,
	live session.Runner,
	d *mapping.AliasDescriptor,
) error {
	if restartsTUI(d) {
		return nil
	}
	changed, err := r.Selection(ctx, threadID, live, d)
	if err != nil {
		return err
	}
	if changed {
		return nil
	}
	return refusal.ErrUnsupported
}

func (r *Restarter) Selection(
	ctx context.Context,
	threadID string,
	live session.Runner,
	d *mapping.AliasDescriptor,
) (
	bool,
	error,
) {
	record, err := r.records.Get(ctx, threadID)
	if err != nil {
		return false, err
	}
	launched := selection.Selection{
		Model: live.LaunchModel, Effort: live.LaunchEffort, PermissionLevel: live.LaunchPermissionLevel,
	}
	desired := selection.Selection{
		Model: record.Model, Effort: record.Effort, PermissionLevel: record.PermissionLevel,
	}
	return r.plans.RestartRequired(d, launched, desired), nil
}

func restartsTUI(
	d *mapping.AliasDescriptor,
) bool {
	submit := d.Presentation.PromptSubmit
	return submit != nil && submit.Strategy == mapping.AliasDescriptorDeliveryRestartTUI
}
