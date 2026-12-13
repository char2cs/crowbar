package migration

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type dropStep struct {
	source      DropSource
	destination DropDestination
}

func DropImpl(
	source DropSource,
	destination DropDestination,
) (
	impl migrate.Impl,
) {
	return migrate.Impl{Apply: dropStep{source: source, destination: destination}.apply}
}

func (s dropStep) apply(
	ctx context.Context,
	env migrate.Env,
	cp *migrate.Checkpoints,
) (
	total migrate.Counts,
	err error,
) {
	present, err := legacyImportLive(env.Home)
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
	if err := writeDropItems(ctx, session, cp, planDrop(legacy)); err != nil {
		return nil, err
	}
	if err := dropLegacyState(ctx, session, cp); err != nil {
		return nil, err
	}
	_, err = removeSources(ctx, env, handedOffSources())
	return nil, err
}

func writeDropItems(
	ctx context.Context,
	session DropSession,
	cp *migrate.Checkpoints,
	items []dropItem,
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
	session DropSession,
	cp *migrate.Checkpoints,
	item dropItem,
) error {
	if cp.Done(item.key) {
		return nil
	}
	if item.op != nil {
		if err := session.PutOperation(ctx, *item.op); err != nil {
			return fmt.Errorf("migration: drop: write %s: %w", item.key, err)
		}
	}
	if err := cp.Mark(item.key, item.counts); err != nil {
		return fmt.Errorf("migration: drop: checkpoint %s: %w", item.key, err)
	}
	return nil
}

func dropLegacyState(
	ctx context.Context,
	session DropSession,
	cp *migrate.Checkpoints,
) error {
	if cp.Done(dropLegacyKey) {
		return nil
	}
	if err := session.DropLegacy(ctx); err != nil {
		return fmt.Errorf("migration: drop: legacy git state: %w", err)
	}
	if err := cp.Mark(dropLegacyKey, migrate.Counts{}); err != nil {
		return fmt.Errorf("migration: drop: checkpoint %s: %w", dropLegacyKey, err)
	}
	return nil
}
