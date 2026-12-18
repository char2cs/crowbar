package create

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/edit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	threadstate "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

func (o *Creator) Create(
	ctx context.Context,
	spec Spec,
) (
	threadrecord.Record,
	error,
) {
	existing, found, err := o.Existing(ctx, spec.ID)
	if err != nil || found {
		return existing, err
	}
	if err := o.requireProvider(ctx, spec); err != nil {
		return threadrecord.Record{}, err
	}
	cwd, err := o.pendingCwd(ctx, spec)
	if err != nil {
		return threadrecord.Record{}, err
	}
	return o.insert(ctx, spec, cwd, threadstate.Pending)
}

func (o *Creator) requireProvider(
	ctx context.Context,
	spec Spec,
) error {
	if spec.ProviderID == "" {
		return nil
	}
	if err := o.deps.Providers.RequireEnabled(ctx, spec.ProviderID); err != nil {
		return fmt.Errorf("thread: create %s: %w", spec.ID, err)
	}
	return nil
}

func (o *Creator) Existing(
	ctx context.Context,
	id string,
) (
	record threadrecord.Record,
	found bool,
	err error,
) {
	deleted, err := o.deps.Records.Deleted(ctx, id)
	if err != nil {
		return threadrecord.Record{}, false, err
	}
	if deleted {
		return threadrecord.Record{}, false, fmt.Errorf("thread: create %s: %w", id, fault.ErrDeleted)
	}
	record, err = o.deps.Records.Get(ctx, id)
	if errors.Is(err, fault.ErrNotFound) {
		return threadrecord.Record{}, false, nil
	}
	if err != nil {
		return threadrecord.Record{}, false, err
	}
	return record, true, nil
}

func (o *Creator) pendingCwd(
	ctx context.Context,
	spec Spec,
) (
	string,
	error,
) {
	if spec.Cwd != "" {
		return spec.Cwd, nil
	}
	declared, err := o.ownerDeclaresFooter(ctx, spec)
	if err != nil {
		return "", err
	}
	bareTerminal := spec.Surface == threadrecord.SurfaceTerminal && spec.Prompt == ""
	if declared && !bareTerminal {
		return "", nil
	}
	return o.placedCwd(ctx, spec)
}

func (o *Creator) ownerDeclaresFooter(
	ctx context.Context,
	spec Spec,
) (
	bool,
	error,
) {
	if spec.Folder == "" {
		return false, nil
	}
	owner, err := o.deps.Owners.Owner(ctx, spec.Folder)
	if err != nil {
		return false, fmt.Errorf("thread: create %s: folder owner: %w", spec.ID, err)
	}
	if owner == "" {
		return false, nil
	}
	declared, err := o.deps.Footers.DeclaresFooter(ctx, domain.ExtensionID(owner))
	if err != nil {
		return false, fmt.Errorf("thread: create %s: footer: %w", spec.ID, err)
	}
	return declared, nil
}

func (o *Creator) placedCwd(
	ctx context.Context,
	spec Spec,
) (
	string,
	error,
) {
	path, err := o.folderPath(ctx, spec)
	if err != nil {
		return "", err
	}
	if path != "" {
		return path, nil
	}
	root, err := o.deps.Roots.Root(ctx, spec.SpaceID)
	if err != nil {
		return "", fmt.Errorf("thread: create %s: space root: %w", spec.ID, err)
	}
	return root, nil
}

func (o *Creator) folderPath(
	ctx context.Context,
	spec Spec,
) (
	string,
	error,
) {
	if spec.Folder == "" {
		return "", nil
	}
	path, err := o.deps.Placement.Path(ctx, spec.Folder)
	if err != nil {
		return "", fmt.Errorf("thread: create %s: folder path: %w", spec.ID, err)
	}
	return path, nil
}

func (o *Creator) insert(
	ctx context.Context,
	spec Spec,
	cwd string,
	state string,
) (
	threadrecord.Record,
	error,
) {
	if !threadrecord.KnownSurface(spec.Surface) {
		return threadrecord.Record{}, fmt.Errorf("thread: create %s: %q: %w", spec.ID, spec.Surface, fault.ErrUnknownSurface)
	}
	placement := folder.Placement{Folder: spec.Folder, ParentThread: domain.ThreadID(spec.ParentThread)}
	if err := o.deps.Placement.Place(ctx, spec.SpaceID, domain.ThreadID(spec.ID), placement); err != nil {
		return threadrecord.Record{}, fmt.Errorf("thread: create %s: place: %w", spec.ID, err)
	}
	record, err := o.deps.Records.Apply(ctx, Create{
		ID:         spec.ID,
		SpaceID:    spec.SpaceID,
		Cwd:        cwd,
		Surface:    spec.Surface,
		ProviderID: spec.ProviderID,
		State:      state,
		Prompt:     spec.Prompt,
		Now:        o.deps.Now(),
	})
	if problem.CodeOf(err) == problem.IDConflict {
		return o.deps.Records.Get(ctx, spec.ID)
	}
	if err != nil {
		return threadrecord.Record{}, err
	}
	seeded, err := o.seedPermissionLevel(ctx, record)
	if err != nil {
		slog.WarnContext(ctx, "thread: seed permission level (best-effort, continuing)", "thread", spec.ID, "err", err)
		return record, nil
	}
	return seeded, nil
}

func (o *Creator) seedPermissionLevel(
	ctx context.Context,
	record threadrecord.Record,
) (
	threadrecord.Record,
	error,
) {
	level, err := o.deps.Permissions.Default(ctx)
	if err != nil {
		return threadrecord.Record{}, fmt.Errorf("default level: %w", err)
	}
	return o.deps.Records.Apply(ctx, edit.SetPermissionLevel{ThreadID: record.ID, Level: level})
}
