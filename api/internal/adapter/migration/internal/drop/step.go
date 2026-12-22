package drop

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/count"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/dropplan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/split"
	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type dropStep struct {
	source      Source
	destination Destination
}

func Impl(
	source Source,
	destination Destination,
) (
	impl migrateapply.Routine,
) {
	return migrateapply.Routine{Apply: dropStep{source: source, destination: destination}.apply}
}

func (s dropStep) apply(
	ctx context.Context,
	env step.Env,
	cp *savepoint.Checkpoints,
) (
	total tally.Counts,
	err error,
) {
	present, err := place.Live(env.Home)
	if err != nil || !present {
		return nil, err
	}
	legacy, err := s.source.Operations(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: drop: read legacy operations: %w", err)
	}
	session, err := s.destination.Open(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: drop: open destination: %w", err)
	}
	defer func() { err = errors.Join(err, session.Close()) }()
	if err := writeDropItems(ctx, session, cp, dropplan.Drop(legacy)); err != nil {
		return nil, err
	}
	if err := dropLegacyState(ctx, session, cp); err != nil {
		return nil, err
	}
	_, err = split.RemoveSources(ctx, env, place.HandedOffSources())
	return nil, err
}

func writeDropItems(
	ctx context.Context,
	session Session,
	cp *savepoint.Checkpoints,
	items []dropplan.Item,
) error {
	for _, item := range items {
		if err := writeDropItem(ctx, session, cp, item); err != nil {
			return err
		}
	}
	return nil
}

func writeDropItem(
	ctx context.Context,
	session Session,
	cp *savepoint.Checkpoints,
	item dropplan.Item,
) error {
	if cp.Done(item.Key) {
		return nil
	}
	if item.Op != nil {
		if err := session.PutOperation(ctx, *item.Op); err != nil {
			return fmt.Errorf("migration: drop: write %s: %w", item.Key, err)
		}
	}
	if err := cp.Mark(item.Key, item.Counts); err != nil {
		return fmt.Errorf("migration: drop: checkpoint %s: %w", item.Key, err)
	}
	return nil
}

func dropLegacyState(
	ctx context.Context,
	session Session,
	cp *savepoint.Checkpoints,
) error {
	if cp.Done(count.DropLegacyKey) {
		return nil
	}
	if err := session.DropLegacy(ctx); err != nil {
		return fmt.Errorf("migration: drop: legacy git state: %w", err)
	}
	if err := cp.Mark(count.DropLegacyKey, tally.Counts{}); err != nil {
		return fmt.Errorf("migration: drop: checkpoint %s: %w", count.DropLegacyKey, err)
	}
	return nil
}
