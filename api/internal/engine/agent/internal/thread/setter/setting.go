package setter

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/command"
)

type setting struct {
	deps Deps
}

func New(
	deps Deps,
) Setter {
	return &setting{deps: deps}
}

func (o *setting) SetPermissionLevel(
	ctx context.Context,
	id string,
	level string,
) error {
	current, err := o.deps.Records.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("thread: set permission level %s: %w", id, err)
	}
	levels, err := o.deps.Permissions.Levels(ctx, current.ProviderID)
	if err != nil {
		return fmt.Errorf("thread: set permission level %s: levels: %w", id, err)
	}
	if !slices.Contains(levels, level) {
		return fmt.Errorf("thread: set permission level %s: %q: %w", id, level, background.ErrLevelRefused)
	}
	if _, err := o.deps.Records.Apply(ctx, command.SetPermissionLevel{ThreadID: id, Level: level, Explicit: true}); err != nil {
		return fmt.Errorf("thread: set permission level %s: %w", id, err)
	}
	return nil
}

func (o *setting) SetSelection(
	ctx context.Context,
	id string,
	modelID string,
	effort string,
) error {
	if _, err := o.deps.Records.Get(ctx, id); err != nil {
		return fmt.Errorf("thread: set selection %s: %w", id, err)
	}
	if _, err := o.deps.Records.Apply(ctx, command.SetSelection{ThreadID: id, Model: modelID, Effort: effort}); err != nil {
		return fmt.Errorf("thread: set selection %s: %w", id, err)
	}
	return nil
}

func (o *setting) SetSurface(
	ctx context.Context,
	id string,
	surface string,
) error {
	if !model.KnownSurface(surface) {
		return fmt.Errorf("thread: set surface %s: %q: %w", id, surface, record.ErrUnknownSurface)
	}
	if _, err := o.deps.Records.Get(ctx, id); err != nil {
		return fmt.Errorf("thread: set surface %s: %w", id, err)
	}
	if _, err := o.deps.Records.Apply(ctx, command.SetSurface{ThreadID: id, Surface: surface}); err != nil {
		return fmt.Errorf("thread: set surface %s: %w", id, err)
	}
	return nil
}
