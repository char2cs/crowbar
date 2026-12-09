package prompt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func (p *Prompt) requireRestart(
	ctx context.Context,
	threadID string,
	live model.Runner,
	d *descriptor.Descriptor,
) error {
	if restartsTUI(d) {
		return nil
	}
	changed, err := p.selectionRestarts(ctx, threadID, live, d)
	if err != nil {
		return err
	}
	if changed {
		return nil
	}
	return ErrUnsupported
}

func (p *Prompt) selectionRestarts(
	ctx context.Context,
	threadID string,
	live model.Runner,
	d *descriptor.Descriptor,
) (
	bool,
	error,
) {
	record, err := p.deps.Records.Get(ctx, threadID)
	if err != nil {
		return false, err
	}
	launched := discovery.Selection{
		Model: live.LaunchModel, Effort: live.LaunchEffort, PermissionLevel: live.LaunchPermissionLevel,
	}
	desired := discovery.Selection{
		Model: record.Model, Effort: record.Effort, PermissionLevel: record.PermissionLevel,
	}
	return discovery.RestartRequired(d, launched, desired), nil
}

func restartsTUI(
	d *descriptor.Descriptor,
) bool {
	submit := d.Presentation.PromptSubmit
	return submit != nil && submit.Strategy == descriptor.DeliveryRestartTUI
}
