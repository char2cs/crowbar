package migration

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type threadStep struct {
	source      SpaceSource
	chats       FolderChats
	destination ThreadDestination
}

func ThreadsImpl(
	source SpaceSource,
	chats FolderChats,
	destination ThreadDestination,
) (
	impl migrate.Impl,
) {
	return migrate.Impl{Apply: threadStep{source: source, chats: chats, destination: destination}.apply}
}

func (s threadStep) apply(
	ctx context.Context,
	env migrate.Env,
	cp *migrate.Checkpoints,
) (
	total migrate.Counts,
	err error,
) {
	items, err := s.plan(ctx, env)
	if err != nil || items == nil {
		return nil, err
	}
	session, err := s.destination.Open(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: threads: open destination: %w", err)
	}
	defer closeThreadSession(session, &err)
	return nil, writeThreadItems(ctx, session, cp, items)
}

func (s threadStep) plan(
	ctx context.Context,
	env migrate.Env,
) (
	items []threadItem,
	err error,
) {
	present, err := legacyStorePresent(env.Home)
	if err != nil || !present {
		return nil, err
	}
	snapshot, err := s.source.Snapshot(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: threads: read legacy store: %w", err)
	}
	chats, err := s.chats.Chats(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: threads: read legacy chats: %w", err)
	}
	return planThreads(env.Home, snapshot, chats)
}

func writeThreadItems(
	ctx context.Context,
	session ThreadSession,
	cp *migrate.Checkpoints,
	items []threadItem,
) error {
	for _, item := range items {
		if err := writeThreadItem(ctx, session, cp, item); err != nil {
			return err
		}
	}
	return nil
}

func writeThreadItem(
	ctx context.Context,
	session ThreadSession,
	cp *migrate.Checkpoints,
	item threadItem,
) error {
	if cp.Done(item.key) {
		return nil
	}
	if err := putThreadItem(ctx, session, item); err != nil {
		return fmt.Errorf("migration: threads: write %s: %w", item.key, err)
	}
	if err := cp.Mark(item.key, item.counts); err != nil {
		return fmt.Errorf("migration: threads: checkpoint %s: %w", item.key, err)
	}
	return nil
}

func putThreadItem(
	ctx context.Context,
	session ThreadSession,
	item threadItem,
) error {
	if item.write.Record.ID == "" {
		return nil
	}
	return session.PutThread(ctx, item.write)
}

func closeThreadSession(
	session ThreadSession,
	err *error,
) {
	*err = errors.Join(*err, session.Close())
}
