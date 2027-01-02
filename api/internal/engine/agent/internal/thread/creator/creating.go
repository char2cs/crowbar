package creator

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/creation"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/queue"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/command"
)

type creating struct {
	deps Deps
}

func New(
	deps Deps,
) Creator {
	return &creating{deps: deps}
}

func (o *creating) Create(
	ctx context.Context,
	spec Spec,
) (
	modelrecord.Record,
	error,
) {
	existing, found, err := o.Existing(ctx, spec.ID)
	if err != nil {
		return existing, err
	}
	if found {
		return existing, o.queueFirst(ctx, existing)
	}
	if err := o.requireProvider(ctx, spec); err != nil {
		return modelrecord.Record{}, err
	}
	if err := o.requireLevel(ctx, spec); err != nil {
		return modelrecord.Record{}, err
	}
	cwd, err := o.pendingCwd(ctx, spec)
	if err != nil {
		return modelrecord.Record{}, err
	}
	created, err := o.insert(ctx, spec, cwd, modelrecord.StatePending)
	if err != nil {
		return created, err
	}
	return created, o.queueFirst(ctx, created)
}

func (o *creating) queueFirst(
	ctx context.Context,
	record modelrecord.Record,
) error {
	isNamed := record.Prompt != "" && record.PromptID != ""
	if !isNamed || modelrecord.StateOf(record) != modelrecord.StatePending {
		return nil
	}
	_, _, err := o.deps.Ledger.Do(ctx, record.ID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		if st.Outcome(record.PromptID).State != prompt.FateUnknown {
			return nil, nil
		}
		return queue.Add(queue.Message{
			RequestID: record.PromptID, Text: record.Prompt, First: true, Person: record.CreatedBy == "",
		})
	})
	if err != nil {
		return fmt.Errorf("thread: create %s: first message: %w", record.ID, err)
	}
	return nil
}

func promptID(
	spec Spec,
) string {
	if spec.Prompt == "" {
		return ""
	}
	return cmp.Or(spec.PromptID, uuid.NewString())
}

func (o *creating) requireProvider(
	ctx context.Context,
	spec Spec,
) error {
	if spec.ProviderID == "" {
		return nil
	}
	if err := o.deps.RequireProvider(ctx, spec.ProviderID); err != nil {
		return fmt.Errorf("thread: create %s: %w", spec.ID, err)
	}
	return nil
}

func (o *creating) requireLevel(
	ctx context.Context,
	spec Spec,
) error {
	if spec.PermissionLevel == "" || spec.ProviderID == "" {
		return nil
	}
	levels, err := o.deps.Levels(ctx, spec.ProviderID)
	if err != nil {
		return fmt.Errorf("thread: create %s: levels: %w", spec.ID, err)
	}
	if !slices.Contains(levels, spec.PermissionLevel) {
		return fmt.Errorf("thread: create %s: %q: %w", spec.ID, spec.PermissionLevel, modelrecord.ErrUnknownLevel)
	}
	return nil
}

func (o *creating) Existing(
	ctx context.Context,
	id string,
) (
	record modelrecord.Record,
	found bool,
	err error,
) {
	deleted, err := o.deps.Records.Deleted(ctx, id)
	if err != nil {
		return modelrecord.Record{}, false, err
	}
	if deleted {
		return modelrecord.Record{}, false, fmt.Errorf("thread: create %s: %w", id, modelrecord.ErrDeleted)
	}
	record, err = o.deps.Records.Get(ctx, id)
	if errors.Is(err, modelrecord.ErrNotFound) {
		return modelrecord.Record{}, false, nil
	}
	if err != nil {
		return modelrecord.Record{}, false, err
	}
	return record, true, nil
}

func (o *creating) pendingCwd(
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
	bareTerminal := spec.Surface == model.SurfaceTerminal && spec.Prompt == ""
	if declared && !bareTerminal {
		return "", nil
	}
	return o.placedCwd(ctx, spec)
}

func (o *creating) ownerDeclaresFooter(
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
	declared, err := o.deps.DeclaresFooter(ctx, extension.ID(owner))
	if err != nil {
		return false, fmt.Errorf("thread: create %s: footer: %w", spec.ID, err)
	}
	return declared, nil
}

func (o *creating) placedCwd(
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
	root, err := o.deps.SpaceRoot(ctx, spec.SpaceID)
	if err != nil {
		return "", fmt.Errorf("thread: create %s: space root: %w", spec.ID, err)
	}
	return root, nil
}

func (o *creating) folderPath(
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

func (o *creating) insert(
	ctx context.Context,
	spec Spec,
	cwd string,
	state string,
) (
	modelrecord.Record,
	error,
) {
	if !model.KnownSurface(spec.Surface) {
		return modelrecord.Record{}, fmt.Errorf("thread: create %s: %q: %w", spec.ID, spec.Surface, modelrecord.ErrUnknownSurface)
	}
	placement := folder.Placement{Folder: spec.Folder, ParentThread: domainthread.ID(spec.ParentThread)}
	if err := o.deps.Placement.Place(ctx, spec.SpaceID, domainthread.ID(spec.ID), placement); err != nil {
		return modelrecord.Record{}, fmt.Errorf("thread: create %s: place: %w", spec.ID, err)
	}
	record, err := o.deps.Records.Apply(ctx, creation.Create{
		ID:              spec.ID,
		SpaceID:         spec.SpaceID,
		Cwd:             cwd,
		Surface:         spec.Surface,
		ProviderID:      spec.ProviderID,
		Model:           spec.Model,
		Effort:          spec.Effort,
		PermissionLevel: spec.PermissionLevel,
		State:           state,
		Prompt:          spec.Prompt,
		PromptID:        promptID(spec),
		CreatedBy:       spec.CreatedBy,
		Now:             o.deps.Now(),
	})
	if problem.CodeOf(err) == problem.IDConflict {
		return o.deps.Records.Get(ctx, spec.ID)
	}
	if err != nil {
		return modelrecord.Record{}, err
	}
	if record.PermissionLevelExplicit {
		return record, nil
	}
	seeded, err := o.seedPermissionLevel(ctx, record)
	if err != nil {
		slog.WarnContext(ctx, "thread: seed permission level (best-effort, continuing)", "thread", spec.ID, "err", err)
		return record, nil
	}
	return seeded, nil
}

func (o *creating) seedPermissionLevel(
	ctx context.Context,
	record modelrecord.Record,
) (
	modelrecord.Record,
	error,
) {
	level, err := o.deps.DefaultLevel(ctx)
	if err != nil {
		return modelrecord.Record{}, fmt.Errorf("default level: %w", err)
	}
	return o.deps.Records.Apply(ctx, command.SetPermissionLevel{ThreadID: record.ID, Level: level})
}
