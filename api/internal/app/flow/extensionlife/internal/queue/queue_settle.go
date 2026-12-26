package queue

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/entry"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
)

const settleFailure = "extensionlife: queued %s: %w"

func (q *queue) route(
	ctx context.Context,
	item entry.QueueEntry,
	packaged map[extension.ID]struct{},
) error {
	_, packagedID := packaged[item.ID]
	superseded := item.Kind == entry.QueuedUninstall && item.Invalid == nil && packagedID
	if superseded {
		return q.settler.Discard(item.Path)
	}
	return q.settle(ctx, item)
}

func (q *queue) settle(
	ctx context.Context,
	item entry.QueueEntry,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if item.Invalid != nil {
		return q.reject(ctx, item, item.Invalid)
	}
	if item.Kind == entry.QueuedUninstall {
		return q.settleUninstall(ctx, item)
	}
	return q.settleInstall(ctx, item)
}

func (q *queue) settleInstall(
	ctx context.Context,
	item entry.QueueEntry,
) error {
	if _, _, err := q.installer.Install(ctx, item.Path); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf(settleFailure, item.Path, err)
		}
		return q.reject(ctx, item, err)
	}
	return q.settler.Discard(item.Path)
}

func (q *queue) settleUninstall(
	ctx context.Context,
	item entry.QueueEntry,
) error {
	honoured, err := q.stillMatches(ctx, item)
	if err != nil {
		return fmt.Errorf(settleFailure, item.Path, err)
	}
	if !honoured {
		return q.settler.Discard(item.Path)
	}
	err = q.installer.Uninstall(ctx, item.ID)
	var remain notice.SecretsRemain
	if errors.As(err, &remain) {
		slog.WarnContext(ctx, "extensionlife: queued removal", "notice", remain.Error())
		return q.settler.Discard(item.Path)
	}
	if err != nil {
		return q.keepOrQuarantine(ctx, item, err)
	}
	return q.settler.Discard(item.Path)
}

func (q *queue) keepOrQuarantine(
	ctx context.Context,
	item entry.QueueEntry,
	cause error,
) error {
	failure := fmt.Errorf(settleFailure, item.Path, cause)
	if ctx.Err() != nil {
		return failure
	}
	return errors.Join(failure, q.settler.Quarantine(item.Path))
}

func (q *queue) stillMatches(
	ctx context.Context,
	item entry.QueueEntry,
) (
	matches bool,
	err error,
) {
	held, err := q.records.Find(ctx, item.ID)
	if err != nil || held == nil {
		return false, err
	}
	return held.Current == item.Release && held.Desired == entry.DesiredDisabled, nil
}

func (q *queue) reject(
	ctx context.Context,
	item entry.QueueEntry,
	cause error,
) error {
	failures := []error{
		fmt.Errorf(settleFailure, item.Path, cause),
		q.settler.Quarantine(item.Path),
	}
	if item.ID != "" {
		failures = append(failures, q.failures.Fail(ctx, item.ID, cause.Error()))
	}
	return errors.Join(failures...)
}
