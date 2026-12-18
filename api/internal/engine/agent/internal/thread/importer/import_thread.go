package importer

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

func (o *Importer) Import(
	ctx context.Context,
	spec Spec,
) (
	threadrecord.Record,
	error,
) {
	existing, found, err := o.deps.Existing.Existing(ctx, spec.ID)
	if err != nil || found {
		return existing, err
	}
	if !threadrecord.KnownSurface(spec.Surface) {
		return threadrecord.Record{}, fmt.Errorf("thread: import %s: %q: %w", spec.ID, spec.Surface, fault.ErrUnknownSurface)
	}
	placement := folder.Placement{Folder: spec.Folder, ParentThread: domain.ThreadID(spec.ParentThread), Order: spec.Order}
	if err = o.deps.Placement.Place(ctx, spec.SpaceID, domain.ThreadID(spec.ID), placement); err != nil {
		return threadrecord.Record{}, fmt.Errorf("thread: import %s: place: %w", spec.ID, err)
	}
	record, err := o.deps.Records.Apply(ctx, Import{Spec: spec})
	if problem.CodeOf(err) == problem.IDConflict {
		return o.deps.Records.Get(ctx, spec.ID)
	}
	return record, err
}
