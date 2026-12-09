package migration

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type pendingStep struct {
	source      SpaceSource
	chats       FolderChats
	destination PendingDestination
	clock       PendingClock
}

func PendingImpl(
	source SpaceSource,
	chats FolderChats,
	destination PendingDestination,
	clock PendingClock,
) (
	impl migrate.Impl,
) {
	step := pendingStep{source: source, chats: chats, destination: destination, clock: clock}
	return migrate.Impl{Apply: step.apply}
}

func (s pendingStep) apply(
	ctx context.Context,
	env migrate.Env,
	cp *migrate.Checkpoints,
) (
	total migrate.Counts,
	err error,
) {
	present, err := legacyStorePresent(env.Home)
	if err != nil || !present {
		return nil, err
	}
	snapshot, err := s.source.Snapshot(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: pending: read legacy store: %w", err)
	}
	chats, err := s.chats.Chats(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: pending: read legacy chats: %w", err)
	}
	items, err := planPending(env.Home, snapshot, chats, s.clock.Now())
	if err != nil {
		return nil, err
	}
	session, err := s.destination.Open(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: pending: open destination: %w", err)
	}
	defer closeFolderSession(session, &err)
	return nil, writePendingItems(ctx, session, cp, items)
}

func writePendingItems(
	ctx context.Context,
	session PendingSession,
	cp *migrate.Checkpoints,
	items []pendingItem,
) error {
	for _, item := range items {
		if err := writePendingItem(ctx, session, cp, item); err != nil {
			return err
		}
	}
	return nil
}

func writePendingItem(
	ctx context.Context,
	session PendingSession,
	cp *migrate.Checkpoints,
	item pendingItem,
) error {
	if cp.Done(item.key) {
		return nil
	}
	if err := putPendingItem(ctx, session, cp, item); err != nil {
		return fmt.Errorf("migration: pending: write %s: %w", item.key, err)
	}
	if err := cp.Mark(item.key, item.counts); err != nil {
		return fmt.Errorf("migration: pending: checkpoint %s: %w", item.key, err)
	}
	return nil
}

func putPendingItem(
	ctx context.Context,
	session PendingSession,
	cp *migrate.Checkpoints,
	item pendingItem,
) error {
	if err := putFolderItem(ctx, session, cp, item.key, item.folder); err != nil {
		return err
	}
	if item.op == nil {
		return nil
	}
	return session.PutOperation(ctx, *item.op)
}
