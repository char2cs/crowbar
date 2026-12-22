package thread

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/ownership"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/space"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/threadplan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type threadStep struct {
	source      space.Source
	chats       ownership.Chats
	destination Destination
}

func Impl(
	source space.Source,
	chats ownership.Chats,
	destination Destination,
) (
	impl migrateapply.Routine,
) {
	return migrateapply.Routine{Apply: threadStep{source: source, chats: chats, destination: destination}.apply}
}

func (s threadStep) apply(
	ctx context.Context,
	env step.Env,
	cp *savepoint.Checkpoints,
) (
	total tally.Counts,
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
	env step.Env,
) (
	items []threadplan.Item,
	err error,
) {
	present, err := viewdb.Present(env.Home)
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
	return threadplan.Threads(env.Home, snapshot, chats)
}

func writeThreadItems(
	ctx context.Context,
	session Session,
	cp *savepoint.Checkpoints,
	items []threadplan.Item,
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
	session Session,
	cp *savepoint.Checkpoints,
	item threadplan.Item,
) error {
	if cp.Done(item.Key) {
		return nil
	}
	if err := putThreadItem(ctx, session, item); err != nil {
		return fmt.Errorf("migration: threads: write %s: %w", item.Key, err)
	}
	if err := cp.Mark(item.Key, item.Counts); err != nil {
		return fmt.Errorf("migration: threads: checkpoint %s: %w", item.Key, err)
	}
	return nil
}

func putThreadItem(
	ctx context.Context,
	session Session,
	item threadplan.Item,
) error {
	if item.Write.Record.ID == "" {
		return nil
	}
	return session.PutThread(ctx, item.Write)
}

func closeThreadSession(
	session Session,
	err *error,
) {
	*err = errors.Join(*err, session.Close())
}
