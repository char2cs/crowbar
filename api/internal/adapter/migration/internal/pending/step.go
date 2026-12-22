package pending

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/folder"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/ownership"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/pendingplan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/space"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type pendingStep struct {
	source      space.Source
	chats       ownership.Chats
	destination Destination
	clock       Clock
}

func Impl(
	source space.Source,
	chats ownership.Chats,
	destination Destination,
	clock Clock,
) (
	impl migrateapply.Routine,
) {
	step := pendingStep{source: source, chats: chats, destination: destination, clock: clock}
	return migrateapply.Routine{Apply: step.apply}
}

func (s pendingStep) apply(
	ctx context.Context,
	env migratestep.Env,
	cp *savepoint.Checkpoints,
) (
	total tally.Counts,
	err error,
) {
	present, err := viewdb.Present(env.Home)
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
	items, err := pendingplan.Pending(env.Home, snapshot, chats, s.clock.Now())
	if err != nil {
		return nil, err
	}
	session, err := s.destination.Open(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: pending: open destination: %w", err)
	}
	defer folder.CloseFolderSession(session, &err)
	return nil, writePendingItems(ctx, session, cp, items)
}

func writePendingItems(
	ctx context.Context,
	session Session,
	cp *savepoint.Checkpoints,
	items []pendingplan.Item,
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
	session Session,
	cp *savepoint.Checkpoints,
	item pendingplan.Item,
) error {
	if cp.Done(item.Key) {
		return nil
	}
	if err := putPendingItem(ctx, session, cp, item); err != nil {
		return fmt.Errorf("migration: pending: write %s: %w", item.Key, err)
	}
	if err := cp.Mark(item.Key, item.Counts); err != nil {
		return fmt.Errorf("migration: pending: checkpoint %s: %w", item.Key, err)
	}
	return nil
}

func putPendingItem(
	ctx context.Context,
	session Session,
	cp *savepoint.Checkpoints,
	item pendingplan.Item,
) error {
	if err := folder.PutFolderItem(ctx, session, cp, item.Key, item.Folder); err != nil {
		return err
	}
	if item.Op == nil {
		return nil
	}
	return session.PutOperation(ctx, *item.Op)
}
