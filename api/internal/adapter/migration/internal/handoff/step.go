package handoff

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoffscan"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func Impl(
	src Sources,
) (
	impl apply.Routine,
) {
	return apply.Routine{Apply: func(
		ctx context.Context,
		env step.Env,
		_ *savepoint.Checkpoints,
	) (
		tally.Counts,
		error,
	) {
		return handoff(ctx, src, env)
	}}
}

func handoff(
	ctx context.Context,
	src Sources,
	env step.Env,
) (
	total tally.Counts,
	err error,
) {
	records, err := handoffRecords(ctx, src, env)
	if err != nil {
		return nil, err
	}
	total = tally.Counts{}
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
	src Sources,
	env step.Env,
) (
	records []handoffrecord.Record,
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
	owners := handoffrecord.NewHandoffOwners(repos, workspaces)
	records = handoffscan.LockRecords(owners, workspaces)
	marks, err := handoffscan.ReadHandoffViewed(handoffscan.ShellDir(env.Home))
	if err != nil {
		env.Log.WarnContext(ctx, "handoff: the viewed marks are left behind", "err", err)
	}
	records = append(records, handoffscan.ViewedRecords(owners, marks)...)
	branchOuts, err := handoffscan.MoveRecords(ctx, src.Ledger, owners, chats)
	if err != nil {
		return nil, err
	}
	return append(records, branchOuts...), nil
}
