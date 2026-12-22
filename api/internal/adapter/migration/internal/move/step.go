package move

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/folderplan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacymove"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/moveplan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/ownership"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/space"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/threadplan"
	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type moveStep struct {
	source  space.Source
	chats   ownership.Chats
	ledger  Ledger
	threads Threads
}

func Impl(
	source space.Source,
	chats ownership.Chats,
	ledger Ledger,
	threads Threads,
) (
	impl migrateapply.Routine,
) {
	return migrateapply.Routine{Apply: moveStep{source: source, chats: chats, ledger: ledger, threads: threads}.apply}
}

func (s moveStep) apply(
	ctx context.Context,
	env step.Env,
	cp *savepoint.Checkpoints,
) (
	total tally.Counts,
	err error,
) {
	items, err := s.plan(ctx, env)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if err := s.write(ctx, cp, item); err != nil {
			return nil, err
		}
	}
	return nil, nil
}

func (s moveStep) plan(
	ctx context.Context,
	env step.Env,
) (
	items []moveplan.Entry,
	err error,
) {
	present, err := place.Live(env.Home)
	if err != nil || !present {
		return nil, err
	}
	snapshot, err := s.source.Snapshot(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: moves: read legacy store: %w", err)
	}
	chats, err := s.chats.Chats(ctx, env.Home)
	if err != nil {
		return nil, fmt.Errorf("migration: moves: read legacy chats: %w", err)
	}
	plan, err := folderplan.New(env.Home, snapshot, chats)
	if err != nil {
		return nil, err
	}
	folders, err := plan.Items()
	if err != nil {
		return nil, err
	}
	threads, err := threadplan.Threads(env.Home, snapshot, chats)
	if err != nil {
		return nil, err
	}
	pending, err := s.pending(ctx, threads)
	if err != nil {
		return nil, err
	}
	return moveplan.Moves(moveplan.NewTargets(plan, folders), pending), nil
}

func (s moveStep) pending(
	ctx context.Context,
	threads []threadplan.Item,
) (
	pending []moveplan.Pending,
	err error,
) {
	for _, item := range threads {
		id := item.Write.Record.ID
		if id == "" {
			continue
		}
		rows, err := s.ledger.Rows(ctx, id.String())
		if err != nil {
			return nil, fmt.Errorf("migration: moves: ledger of thread %s: %w", id, err)
		}
		move, found := legacymove.PendingDecoded(rows)
		if found && move.IsPlain() {
			pending = append(pending, moveplan.Pending{Thread: id, Move: move})
		}
	}
	return pending, nil
}

func (s moveStep) write(
	ctx context.Context,
	cp *savepoint.Checkpoints,
	item moveplan.Entry,
) error {
	if cp.Done(item.Key) {
		return nil
	}
	if item.Folder != "" {
		if err := s.threads.Move(ctx, item.Thread, item.Folder); err != nil {
			return fmt.Errorf("migration: moves: move %s: %w", item.Thread, err)
		}
	}
	if err := cp.Mark(item.Key, item.Counts); err != nil {
		return fmt.Errorf("migration: moves: checkpoint %s: %w", item.Key, err)
	}
	return nil
}
