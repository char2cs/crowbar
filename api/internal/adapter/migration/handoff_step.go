package migration

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func HandoffImpl(
	src HandoffSources,
) (
	impl migrate.Impl,
) {
	return migrate.Impl{Apply: func(
		ctx context.Context,
		env migrate.Env,
		_ *migrate.Checkpoints,
	) (
		migrate.Counts,
		error,
	) {
		return handoff(ctx, src, env)
	}}
}

func handoff(
	ctx context.Context,
	src HandoffSources,
	env migrate.Env,
) (
	total migrate.Counts,
	err error,
) {
	records, err := handoffRecords(ctx, src, env)
	if err != nil {
		return nil, err
	}
	total = migrate.Counts{}
	for _, record := range records {
		value, err := json.Marshal(record.Value)
		if err != nil {
			return total, fmt.Errorf("handoff: encode %s: %w", record.Key, err)
		}
		if err := src.Store.Put(ctx, record.Key, value); err != nil {
			return total, fmt.Errorf("handoff: put %s: %w", record.Key, err)
		}
		total.Add(record.Counts)
	}
	return total, nil
}

func handoffRecords(
	ctx context.Context,
	src HandoffSources,
	env migrate.Env,
) (
	records []handoffRecord,
	err error,
) {
	repos, err := src.Records.Repos(ctx)
	if err != nil {
		return nil, fmt.Errorf("handoff: repos: %w", err)
	}
	workspaces, err := src.Records.Workspaces(ctx)
	if err != nil {
		return nil, fmt.Errorf("handoff: workspaces: %w", err)
	}
	chats, _, err := src.Placements.Chats(ctx)
	if err != nil {
		return nil, fmt.Errorf("handoff: chats: %w", err)
	}
	owners := newHandoffOwners(repos, workspaces)
	records = handoffLockRecords(owners, workspaces)
	marks, err := readHandoffViewed(handoffShellDir(env.Home))
	if err != nil {
		env.Log.WarnContext(ctx, "handoff: the viewed marks are left behind", "err", err)
	}
	records = append(records, handoffViewedRecords(owners, marks)...)
	branchOuts, err := handoffMoveRecords(ctx, src.Ledger, owners, chats)
	if err != nil {
		return nil, err
	}
	return append(records, branchOuts...), nil
}
