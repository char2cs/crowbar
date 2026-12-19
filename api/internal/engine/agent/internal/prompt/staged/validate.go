package staged

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
)

func (s *Selector) Validate(
	ctx context.Context,
	threadID string,
	provider string,
	selection *modelselection.Chat,
) error {
	if selection == nil || *selection == (modelselection.Chat{}) {
		return nil
	}
	if provider == "" {
		record, err := s.deps.Records.Get(ctx, threadID)
		if err != nil {
			return err
		}
		provider = record.ProviderID
	}
	return s.validateForProvider(ctx, threadID, provider, *selection)
}

func (s *Selector) validateForProvider(
	ctx context.Context,
	threadID string,
	providerID string,
	selection modelselection.Chat,
) error {
	target, err := s.deps.Agents.Resolve(ctx, threadID, providerID)
	if err != nil {
		return fmt.Errorf("prompt: send: validate selection: %w", err)
	}
	d := target.Descriptor
	models := s.deps.Offers.Models(d)
	modelRefused := listedWithout(models, selection.Model) || undiscoverable(models, d)
	if selection.Model != "" && modelRefused {
		return fmt.Errorf("prompt: set selection: %q declares no model %q: %w", d.ID, selection.Model, problem.ErrInvalidArgument)
	}
	efforts := s.deps.Offers.Efforts(d, selection.Model)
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
