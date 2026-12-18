package prompt

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func (p *Prompt) SetSelection(
	ctx context.Context,
	threadID string,
	modelID string,
	effort string,
) error {
	hold, _, err := p.deps.Holds.Acquire(ctx, threadID)
	if err != nil {
		return fmt.Errorf("prompt: set selection: %w", err)
	}
	defer hold.Release()
	if err := p.validateStaged(ctx, threadID, "", &modelselection.Chat{Model: modelID, Effort: effort}); err != nil {
		return err
	}
	return p.setSelectionHeld(ctx, threadID, modelID, effort)
}

func (p *Prompt) commitStaged(
	ctx context.Context,
	threadID string,
	selection *modelselection.Chat,
) error {
	if selection == nil || p.holdsSelection(ctx, threadID, *selection) {
		return nil
	}
	if err := p.requireAccepting(ctx, threadID); err != nil {
		return err
	}
	return p.setSelectionHeld(ctx, threadID, selection.Model, selection.Effort)
}

func (p *Prompt) holdsSelection(
	ctx context.Context,
	threadID string,
	selection modelselection.Chat,
) bool {
	current, err := p.deps.Records.Get(ctx, threadID)
	return err == nil && current.Model == selection.Model && current.Effort == selection.Effort
}

func (p *Prompt) setSelectionHeld(
	ctx context.Context,
	threadID string,
	modelID string,
	effort string,
) error {
	before, beforeErr := p.deps.Records.Get(ctx, threadID)
	if err := p.deps.Selections.SetSelection(ctx, threadID, modelID, effort); err != nil {
		return err
	}
	st, err := p.deps.Ledger.State(ctx, threadID)
	if err != nil || beforeErr != nil {
		slog.WarnContext(ctx, "prompt: skip selection dividers", "thread_id", threadID, "err", errors.Join(beforeErr, err))
		return nil
	}
	if _, turned := st.LastTurn(); !turned {
		return nil
	}
	if modelID != before.Model {
		p.divide(ctx, threadID, transcript.LedgerMarkerModelChanged, modelID)
	}
	if effort != before.Effort && effort != cmp.Or(before.Effort, st.ReportedEffort()) {
		p.divide(ctx, threadID, transcript.LedgerMarkerEffortChanged, effort)
	}
	return nil
}

func (p *Prompt) divide(
	ctx context.Context,
	threadID string,
	kind string,
	detail string,
) {
	row, err := transcript.LedgerNewRow(transcript.LedgerKindMarker, "", "", transcript.AliasLedgerMarker{Kind: kind, Detail: detail})
	if err == nil {
		_, _, err = p.deps.Ledger.Append(context.WithoutCancel(ctx), threadID, row)
	}
	if err != nil {
		slog.WarnContext(ctx, "prompt: record divider (best-effort, continuing)", "thread_id", threadID, "kind", kind, "err", err)
	}
}

func (p *Prompt) validateStaged(
	ctx context.Context,
	threadID string,
	provider string,
	selection *modelselection.Chat,
) error {
	if selection == nil || *selection == (modelselection.Chat{}) {
		return nil
	}
	if provider == "" {
		record, err := p.deps.Records.Get(ctx, threadID)
		if err != nil {
			return err
		}
		provider = record.ProviderID
	}
	return p.validateForProvider(ctx, threadID, provider, *selection)
}

func (p *Prompt) validateForProvider(
	ctx context.Context,
	threadID string,
	providerID string,
	selection modelselection.Chat,
) error {
	target, err := p.deps.Agents.Resolve(ctx, threadID, providerID)
	if err != nil {
		return fmt.Errorf("prompt: send: validate selection: %w", err)
	}
	d := target.Descriptor
	models := p.deps.Offers.Models(d)
	modelRefused := listedWithout(models, selection.Model) || undiscoverable(models, d)
	if selection.Model != "" && modelRefused {
		return fmt.Errorf("prompt: set selection: %q declares no model %q: %w", d.ID, selection.Model, problem.ErrInvalidArgument)
	}
	efforts := p.deps.Offers.Efforts(d, selection.Model)
	effortRefused := listedWithout(efforts, selection.Effort) || undiscoverable(efforts, d)
	if selection.Effort != "" && effortRefused {
		return fmt.Errorf("prompt: set selection: %q declares no effort %q for model %q: %w",
			d.ID, selection.Effort, selection.Model, problem.ErrInvalidArgument)
	}
	return nil
}

func discoversModels(
	d *mapping.AliasDescriptor,
) bool {
	return d.Model != nil && (d.Model.Discover != nil || d.Model.Manifest != nil)
}

func listedWithout(
	known []string,
	want string,
) bool {
	return len(known) > 0 && !slices.Contains(known, want)
}

func undiscoverable(
	known []string,
	d *mapping.AliasDescriptor,
) bool {
	return len(known) == 0 && !discoversModels(d)
}
