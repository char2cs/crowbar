package prompt

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func (p *Prompt) requireRestart(
	ctx context.Context,
	threadID string,
	live session.Runner,
	d *mapping.AliasDescriptor,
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
	live session.Runner,
	d *mapping.AliasDescriptor,
) (
	bool,
	error,
) {
	record, err := p.deps.Records.Get(ctx, threadID)
	if err != nil {
		return false, err
	}
	launched := selection.Selection{
		Model: live.LaunchModel, Effort: live.LaunchEffort, PermissionLevel: live.LaunchPermissionLevel,
	}
	desired := selection.Selection{
		Model: record.Model, Effort: record.Effort, PermissionLevel: record.PermissionLevel,
	}
	return p.deps.RestartPlans.RestartRequired(d, launched, desired), nil
}

func restartsTUI(
	d *mapping.AliasDescriptor,
) bool {
	submit := d.Presentation.PromptSubmit
	return submit != nil && submit.Strategy == mapping.AliasDescriptorDeliveryRestartTUI
}
