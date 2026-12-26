package queue

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/entry"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

const drainFailure = "extensionlife: drain queue: %w"

func (q *queue) Drain(
	ctx context.Context,
) error {
	entries, err := q.files.Pending(ctx)
	if err != nil {
		return fmt.Errorf(drainFailure, err)
	}
	slices.SortStableFunc(entries, byIDThenVersion)
	packaged := packagedIDs(entries)
	failures := make([]error, 0, len(entries))
	for _, item := range entries {
		failures = append(failures, q.route(ctx, item, packaged))
	}
	return errors.Join(failures...)
}

func byIDThenVersion(
	left entry.QueueEntry,
	right entry.QueueEntry,
) int {
	if order := cmp.Compare(left.ID, right.ID); order != 0 {
		return order
	}
	return left.Release.Version.Compare(right.Release.Version)
}

func packagedIDs(
	entries []entry.QueueEntry,
) (
	packaged map[extension.ID]struct{},
) {
	packaged = make(map[extension.ID]struct{}, len(entries))
	for _, item := range entries {
		if item.Kind == entry.QueuedPackage && item.Invalid == nil {
			packaged[item.ID] = struct{}{}
		}
	}
	return packaged
}
