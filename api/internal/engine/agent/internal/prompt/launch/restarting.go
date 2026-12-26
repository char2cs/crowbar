package launch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type restarting struct {
	records  Records
	required func(d *mapping.AliasDescriptor, launched, desired selection.Selection) bool
}

func New(
	records Records,
	required func(d *mapping.AliasDescriptor, launched, desired selection.Selection) bool,
) Restarter {
	return &restarting{records: records, required: required}
}

func (r *restarting) Require(
	ctx context.Context,
	threadID string,
	live model.Runner,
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
	return submission.ErrUnsupported
}

func (r *restarting) Selection(
	ctx context.Context,
	threadID string,
	live model.Runner,
	d *mapping.AliasDescriptor,
) (
	bool,
	error,
) {
	current, err := r.records.Get(ctx, threadID)
	if err != nil {
		return false, err
	}
	launched := selection.Selection{
		Model: live.LaunchModel, Effort: live.LaunchEffort, PermissionLevel: live.LaunchPermissionLevel,
	}
	desired := selection.Selection{
		Model: current.Model, Effort: current.Effort, PermissionLevel: current.PermissionLevel,
	}
	return r.required(d, launched, desired), nil
}

func restartsTUI(
	d *mapping.AliasDescriptor,
) bool {
	submit := d.Presentation.PromptSubmit
	return submit != nil && submit.Strategy == mapping.AliasDescriptorDeliveryRestartTUI
}
