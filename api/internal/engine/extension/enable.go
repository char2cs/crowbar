package extension

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	activatedEvent  = "extension.activated"
	enableFailure   = "extension: enable %s: %w"
	disableFailure  = "extension: disable %s: %w"
	scheduleFailure = "extension: schedule of %s: %w"
	activateWarning = "extension: activation failed"
	notInstalled    = "extension %s"
)

func (e *Extension) Enable(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	if e.enabled(id) {
		return nil
	}
	if err := e.declare(ctx, id); err != nil {
		return fmt.Errorf(enableFailure, id, err)
	}
	if err := e.registry.Enable(ctx, id); err != nil {
		return fmt.Errorf(enableFailure, id, err)
	}
	if err := e.register(id); err != nil {
		return errors.Join(fmt.Errorf(enableFailure, id, err), e.registry.Disable(ctx, id))
	}
	e.activate(ctx, id)
	return nil
}

func (e *Extension) Disable(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	name := e.displayName(id)
	if err := e.registry.Disable(ctx, id); err != nil {
		return fmt.Errorf(disableFailure, id, err)
	}
	e.timers.Unregister(id)
	drained := e.Drain(ctx, id)
	e.continuations.Disable(id, name)
	return errors.Join(
		drained,
		e.operations.end(ctx, id, name),
		e.decorations.DeleteExtension(ctx, id),
		e.constraints.DropExtension(ctx, id.String()),
		e.ignores.Clear(ctx, id),
	)
}

func (e *Extension) Restart(
	id domain.ExtensionID,
) {
	e.containment.Restart(id)
}

func (e *Extension) declare(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	held, err := e.registry.Find(ctx, id)
	if err != nil {
		return err
	}
	if held == nil {
		return model.NotFound{What: fmt.Sprintf(notInstalled, id)}
	}
	unpacked := bundle.Unpacked{ID: id, Version: held.Current.Version.String(), Digest: held.Current.Digest}
	offer, _, _, err := e.reader.Read(unpacked)
	if err != nil {
		return err
	}
	return e.registry.Declare(offer)
}

func (e *Extension) register(
	id domain.ExtensionID,
) error {
	entry, found := e.entry(id)
	if !found {
		return nil
	}
	entries := make([]schedule.Entry, 0, len(entry.Contributions.Schedule))
	for _, declared := range entry.Contributions.Schedule {
		every, err := time.ParseDuration(declared.Every)
		if err != nil {
			return fmt.Errorf(scheduleFailure, id, err)
		}
		entries = append(entries, schedule.Entry{ID: declared.ID, Every: every})
	}
	return e.timers.Register(id, entries)
}

func (e *Extension) activate(
	ctx context.Context,
	id domain.ExtensionID,
) {
	for _, spaceID := range e.opened.list() {
		call, err := e.scope(ctx, spaceID)
		if err == nil {
			err = e.Event(ctx, id, "", activatedEvent, signalPayload, call)
		}
		if err != nil {
			e.logger.WarnContext(ctx, activateWarning, "extension", id, "space", spaceID, "error", err)
		}
	}
}

func (e *Extension) scope(
	ctx context.Context,
	spaceID string,
) (
	call CallContext,
	err error,
) {
	held, err := e.spaces.Get(ctx, spaceID)
	if err != nil {
		return call, err
	}
	return CallContext{ContextScope: contract.ContextScope{SpaceID: held.ID, SpaceRoot: held.Root}}, nil
}

func (e *Extension) entry(
	id domain.ExtensionID,
) (
	found registry.Entry,
	enabled bool,
) {
	entries := e.registry.Contributions().Entries
	index := slices.IndexFunc(entries, func(held registry.Entry) bool {
		return held.ID == id.String()
	})
	if index < 0 {
		return found, false
	}
	return entries[index], true
}

func (e *Extension) enabled(
	id domain.ExtensionID,
) bool {
	_, enabled := e.entry(id)
	return enabled
}

func (e *Extension) displayName(
	id domain.ExtensionID,
) string {
	entry, enabled := e.entry(id)
	if !enabled || entry.Name == "" {
		return id.String()
	}
	return entry.Name
}
