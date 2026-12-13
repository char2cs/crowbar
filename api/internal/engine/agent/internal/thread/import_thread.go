package thread

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func (t *Thread) Import(
	ctx context.Context,
	spec ImportSpec,
) (
	Record,
	error,
) {
	existing, found, err := t.existing(ctx, spec.ID)
	if err != nil || found {
		return existing, err
	}
	if !KnownSurface(spec.Surface) {
		return Record{}, fmt.Errorf("thread: import %s: %q: %w", spec.ID, spec.Surface, ErrUnknownSurface)
	}
	placement := folder.Placement{Folder: spec.Folder, ParentThread: domain.ThreadID(spec.ParentThread), Order: spec.Order}
	if err = t.deps.Placement.Place(ctx, spec.SpaceID, domain.ThreadID(spec.ID), placement); err != nil {
		return Record{}, fmt.Errorf("thread: import %s: place: %w", spec.ID, err)
	}
	record, err := t.deps.Records.Apply(ctx, RecordImport{Spec: spec})
	if problem.CodeOf(err) == problem.IDConflict {
		return t.deps.Records.Get(ctx, spec.ID)
	}
	return record, err
}
