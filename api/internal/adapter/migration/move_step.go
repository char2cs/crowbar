package migration

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type moveStep struct {
	source  SpaceSource
	chats   FolderChats
	ledger  MoveLedger
	threads MoveThreads
}

func MoveImpl(
	source SpaceSource,
	chats FolderChats,
	ledger MoveLedger,
	threads MoveThreads,
) (
	impl migrate.Impl,
) {
	return migrate.Impl{Apply: moveStep{source: source, chats: chats, ledger: ledger, threads: threads}.apply}
}

func (s moveStep) apply(
	ctx context.Context,
	env migrate.Env,
	cp *migrate.Checkpoints,
) (
	total migrate.Counts,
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
	env migrate.Env,
) (
	items []moveEntry,
	err error,
) {
	present, err := legacyStorePresent(env.Home)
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
	plan, err := newFolderPlan(env.Home, snapshot, chats)
	if err != nil {
		return nil, err
	}
	folders, err := plan.items()
	if err != nil {
		return nil, err
	}
	threads, err := planThreads(env.Home, snapshot, chats)
	if err != nil {
		return nil, err
	}
	pending, err := s.pending(ctx, threads)
	if err != nil {
		return nil, err
	}
	return planMoves(newMoveTargets(plan, folders), pending), nil
}

func (s moveStep) pending(
	ctx context.Context,
	threads []threadItem,
) (
	pending []movePending,
	err error,
) {
	for _, item := range threads {
		id := item.write.Record.ID
		if id == "" {
			continue
		}
		rows, err := s.ledger.Rows(ctx, id.String())
		if err != nil {
			return nil, fmt.Errorf("migration: moves: ledger of thread %s: %w", id, err)
		}
		move, found := pendingLegacyMove(rows)
		if found && move.isPlain() {
			pending = append(pending, movePending{thread: id, move: move})
		}
	}
	return pending, nil
}

func (s moveStep) write(
	ctx context.Context,
	cp *migrate.Checkpoints,
	item moveEntry,
) error {
	if cp.Done(item.key) {
		return nil
	}
	if item.folder != "" {
		if err := s.threads.Move(ctx, item.thread, item.folder); err != nil {
			return fmt.Errorf("migration: moves: move %s: %w", item.thread, err)
		}
	}
	if err := cp.Mark(item.key, item.counts); err != nil {
		return fmt.Errorf("migration: moves: checkpoint %s: %w", item.key, err)
	}
	return nil
}
