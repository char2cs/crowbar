package extensionlife

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

const (
	settleFailure  = "extensionlife: queued %s: %w"
	desiredDisable = "disabled"
)

func (q *Queue) route(
	ctx context.Context,
	entry QueueEntry,
	packaged map[extension.ID]struct{},
) error {
	_, packagedID := packaged[entry.ID]
	superseded := entry.Kind == QueuedUninstall && entry.Invalid == nil && packagedID
	if superseded {
		return q.settler.Discard(entry.Path)
	}
	return q.settle(ctx, entry)
}

func (q *Queue) settle(
	ctx context.Context,
	entry QueueEntry,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if entry.Invalid != nil {
		return q.reject(ctx, entry, entry.Invalid)
	}
	if entry.Kind == QueuedUninstall {
		return q.settleUninstall(ctx, entry)
	}
	return q.settleInstall(ctx, entry)
}

func (q *Queue) settleInstall(
	ctx context.Context,
	entry QueueEntry,
) error {
	if _, err := q.installer.Install(ctx, entry.Path); err != nil {
		return q.reject(ctx, entry, err)
	}
	return q.settler.Discard(entry.Path)
}

func (q *Queue) settleUninstall(
	ctx context.Context,
	entry QueueEntry,
) error {
	honoured, err := q.stillMatches(ctx, entry)
	if err != nil {
		return fmt.Errorf(settleFailure, entry.Path, err)
	}
	if !honoured {
		return q.settler.Discard(entry.Path)
	}
	if err = q.installer.Uninstall(ctx, entry.ID); err != nil {
		return errors.Join(
			fmt.Errorf(settleFailure, entry.Path, err),
			q.settler.Quarantine(entry.Path),
		)
	}
	return q.settler.Discard(entry.Path)
}

func (q *Queue) stillMatches(
	ctx context.Context,
	entry QueueEntry,
) (
	matches bool,
	err error,
) {
	held, err := q.records.Find(ctx, entry.ID)
	if err != nil || held == nil {
		return false, err
	}
	return held.Current == entry.Release && held.Desired == desiredDisable, nil
}

func (q *Queue) reject(
	ctx context.Context,
	entry QueueEntry,
	cause error,
) error {
	failures := []error{
		fmt.Errorf(settleFailure, entry.Path, cause),
		q.settler.Quarantine(entry.Path),
	}
	if entry.ID != "" {
		failures = append(failures, q.failures.Fail(ctx, entry.ID, cause.Error()))
	}
	return errors.Join(failures...)
}
