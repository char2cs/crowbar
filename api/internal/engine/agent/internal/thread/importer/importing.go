package importer

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/creation"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type importing struct {
	deps Deps
}

func New(
	deps Deps,
) Importer {
	return &importing{deps: deps}
}

func (o *importing) Import(
	ctx context.Context,
	spec creation.ImportSpec,
) (
	modelrecord.Record,
	error,
) {
	existing, found, err := o.deps.Existing.Existing(ctx, spec.ID)
	if err != nil || found {
		return existing, err
	}
	if !model.KnownSurface(spec.Surface) {
		return modelrecord.Record{}, fmt.Errorf("thread: import %s: %q: %w", spec.ID, spec.Surface, modelrecord.ErrUnknownSurface)
	}
	placement := folder.Placement{Folder: spec.Folder, ParentThread: domainthread.ID(spec.ParentThread), Order: spec.Order}
	if err = o.deps.Placement.Place(ctx, spec.SpaceID, domainthread.ID(spec.ID), placement); err != nil {
		return modelrecord.Record{}, fmt.Errorf("thread: import %s: place: %w", spec.ID, err)
	}
	record, err := o.deps.Records.Apply(ctx, creation.Import{Spec: spec})
	if problem.CodeOf(err) == problem.IDConflict {
		return o.deps.Records.Get(ctx, spec.ID)
	}
	return record, err
}
