package thread

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func (t *Thread) Create(
	ctx context.Context,
	spec CreateSpec,
) (
	Record,
	error,
) {
	existing, found, err := t.existing(ctx, spec.ID)
	if err != nil || found {
		return existing, err
	}
	if err := t.requireProvider(ctx, spec); err != nil {
		return Record{}, err
	}
	cwd, err := t.pendingCwd(ctx, spec)
	if err != nil {
		return Record{}, err
	}
	return t.insert(ctx, spec, cwd, StatePending)
}

func (t *Thread) requireProvider(
	ctx context.Context,
	spec CreateSpec,
) error {
	if spec.ProviderID == "" {
		return nil
	}
	if err := t.deps.Providers.RequireEnabled(ctx, spec.ProviderID); err != nil {
		return fmt.Errorf("thread: create %s: %w", spec.ID, err)
	}
	return nil
}

func (t *Thread) existing(
	ctx context.Context,
	id string,
) (
	record Record,
	found bool,
	err error,
) {
	deleted, err := t.deps.Records.Deleted(ctx, id)
	if err != nil {
		return Record{}, false, err
	}
	if deleted {
		return Record{}, false, fmt.Errorf("thread: create %s: %w", id, ErrDeleted)
	}
	record, err = t.deps.Records.Get(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return Record{}, false, nil
	}
	if err != nil {
		return Record{}, false, err
	}
	return record, true, nil
}

func (t *Thread) pendingCwd(
	ctx context.Context,
	spec CreateSpec,
) (
	string,
	error,
) {
	if spec.Cwd != "" {
		return spec.Cwd, nil
	}
	declared, err := t.ownerDeclaresFooter(ctx, spec)
	if err != nil {
		return "", err
	}
	bareTerminal := spec.Surface == SurfaceTerminal && spec.Prompt == ""
	if declared && !bareTerminal {
		return "", nil
	}
	return t.placedCwd(ctx, spec)
}

func (t *Thread) ownerDeclaresFooter(
	ctx context.Context,
	spec CreateSpec,
) (
	bool,
	error,
) {
	if spec.Folder == "" {
		return false, nil
	}
	owner, err := t.deps.Owners.Owner(ctx, spec.Folder)
	if err != nil {
		return false, fmt.Errorf("thread: create %s: folder owner: %w", spec.ID, err)
	}
	if owner == "" {
		return false, nil
	}
	declared, err := t.deps.Footers.DeclaresFooter(ctx, extension.ID(owner))
	if err != nil {
		return false, fmt.Errorf("thread: create %s: footer: %w", spec.ID, err)
	}
	return declared, nil
}

func (t *Thread) placedCwd(
	ctx context.Context,
	spec CreateSpec,
) (
	string,
	error,
) {
	path, err := t.folderPath(ctx, spec)
	if err != nil {
		return "", err
	}
	if path != "" {
		return path, nil
	}
	root, err := t.deps.Roots.Root(ctx, spec.SpaceID)
	if err != nil {
		return "", fmt.Errorf("thread: create %s: space root: %w", spec.ID, err)
	}
	return root, nil
}

func (t *Thread) folderPath(
	ctx context.Context,
	spec CreateSpec,
) (
	string,
	error,
) {
	if spec.Folder == "" {
		return "", nil
	}
	path, err := t.deps.Placement.Path(ctx, spec.Folder)
	if err != nil {
		return "", fmt.Errorf("thread: create %s: folder path: %w", spec.ID, err)
	}
	return path, nil
}

func (t *Thread) insert(
	ctx context.Context,
	spec CreateSpec,
	cwd string,
	state string,
) (
	Record,
	error,
) {
	if !KnownSurface(spec.Surface) {
		return Record{}, fmt.Errorf("thread: create %s: %q: %w", spec.ID, spec.Surface, ErrUnknownSurface)
	}
	placement := folder.Placement{Folder: spec.Folder, ParentThread: thread.ID(spec.ParentThread)}
	if err := t.deps.Placement.Place(ctx, spec.SpaceID, thread.ID(spec.ID), placement); err != nil {
		return Record{}, fmt.Errorf("thread: create %s: place: %w", spec.ID, err)
	}
	record, err := t.deps.Records.Apply(ctx, RecordCreate{
		ID:         spec.ID,
		SpaceID:    spec.SpaceID,
		Cwd:        cwd,
		Surface:    spec.Surface,
		ProviderID: spec.ProviderID,
		State:      state,
		Prompt:     spec.Prompt,
		Now:        t.deps.Now(),
	})
	if problem.CodeOf(err) == problem.IDConflict {
		return t.deps.Records.Get(ctx, spec.ID)
	}
	if err != nil {
		return Record{}, err
	}
	seeded, err := t.seedPermissionLevel(ctx, record)
	if err != nil {
		slog.WarnContext(ctx, "thread: seed permission level (best-effort, continuing)", "thread", spec.ID, "err", err)
		return record, nil
	}
	return seeded, nil
}

func (t *Thread) seedPermissionLevel(
	ctx context.Context,
	record Record,
) (
	Record,
	error,
) {
	level, err := t.deps.Permissions.Default(ctx)
	if err != nil {
		return Record{}, fmt.Errorf("default level: %w", err)
	}
	return t.deps.Records.Apply(ctx, RecordSetPermissionLevel{ThreadID: record.ID, Level: level})
}
