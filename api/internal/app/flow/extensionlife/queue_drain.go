package extensionlife

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const drainFailure = "extensionlife: drain queue: %w"

func (q *Queue) Drain(
	ctx context.Context,
) error {
	entries, err := q.files.Pending(ctx)
	if err != nil {
		return fmt.Errorf(drainFailure, err)
	}
	slices.SortStableFunc(entries, byIDThenVersion)
	packaged := packagedIDs(entries)
	failures := make([]error, 0, len(entries))
	for _, entry := range entries {
		failures = append(failures, q.route(ctx, entry, packaged))
	}
	return errors.Join(failures...)
}

func (q *Queue) Cancel(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	entries, err := q.files.Pending(ctx)
	if err != nil {
		return fmt.Errorf(drainFailure, err)
	}
	failures := make([]error, 0, len(entries))
	for _, entry := range entries {
		failures = append(failures, q.cancelUninstall(entry, id))
	}
	return errors.Join(failures...)
}

func (q *Queue) cancelUninstall(
	entry QueueEntry,
	id domain.ExtensionID,
) error {
	cancels := entry.Kind == QueuedUninstall && entry.ID == id && entry.Invalid == nil
	if !cancels {
		return nil
	}
	return q.settler.Discard(entry.Path)
}

func byIDThenVersion(
	left QueueEntry,
	right QueueEntry,
) int {
	if order := cmp.Compare(left.ID, right.ID); order != 0 {
		return order
	}
	return left.Release.Version.Compare(right.Release.Version)
}

func packagedIDs(
	entries []QueueEntry,
) (
	packaged map[domain.ExtensionID]struct{},
) {
	packaged = make(map[domain.ExtensionID]struct{}, len(entries))
	for _, entry := range entries {
		if entry.Kind == QueuedPackage && entry.Invalid == nil {
			packaged[entry.ID] = struct{}{}
		}
	}
	return packaged
}
