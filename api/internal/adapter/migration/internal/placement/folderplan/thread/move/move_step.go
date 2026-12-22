package move

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/thread"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/entitycount"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/movestate"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/ownership"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

type moveStep struct {
	source  snapshot.Source
	chats   ownership.Chats
	ledger  handoffrecord.Ledger
	threads Threads
}

func Impl(
	source snapshot.Source,
	chats ownership.Chats,
	ledger handoffrecord.Ledger,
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
	items []Entry,
	err error,
) {
	present, err := location.Live(env.Home)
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
	threads, err := thread.Threads(env.Home, snapshot, chats)
	if err != nil {
		return nil, err
	}
	pending, err := s.pending(ctx, threads)
	if err != nil {
		return nil, err
	}
	return Moves(NewTargets(plan, folders), pending), nil
}

func (s moveStep) pending(
	ctx context.Context,
	threads []thread.Item,
) (
	pending []Pending,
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
		move, found := movestate.PendingDecoded(rows)
		if found && move.IsPlain() {
			pending = append(pending, Pending{Thread: id, Move: move})
		}
	}
	return pending, nil
}

func (s moveStep) write(
	ctx context.Context,
	cp *savepoint.Checkpoints,
	item Entry,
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

func Moves(
	targets moveTargets,
	pending []Pending,
) (
	items []Entry,
) {
	for _, p := range pending {
		items = append(items, planMove(targets, p))
	}
	return items
}

func planMove(
	targets moveTargets,
	p Pending,
) (
	item Entry,
) {
	folder, migrated := targets.folderOf(p.Move.To)
	if !migrated {
		return Entry{Key: entitycount.SkippedMoveKeyPrefix + p.Thread.String(), Counts: tally.Counts{entitycount.MovesDropped: 1}}
	}
	counts := tally.Counts{entitycount.MovesRequested: 1}
	if p.Move.Dropped {
		counts[entitycount.LegacyMoveField] = 1
	}
	return Entry{Key: entitycount.MoveKeyPrefix + p.Thread.String(), Counts: counts, Thread: p.Thread, Folder: folder}
}
