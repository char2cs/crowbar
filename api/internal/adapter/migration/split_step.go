package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

const (
	splitSubject  = "state/view.db and the agent stores → one store per owner"
	removeSubject = "split sources, kept in the backup"
)

func SplitImpl() (
	impl migrate.Impl,
) {
	return migrate.Impl{Apply: applySplit}
}

func PlanSplit(
	_ context.Context,
	env migrate.Env,
) (
	plan migrate.Plan,
	err error,
) {
	present, err := presentSources(env.Home)
	if err != nil || len(present) == 0 {
		return migrate.Plan{}, err
	}
	return migrate.Plan{
		Actions: []migrate.Action{
			{Kind: migrate.Convert, Subject: splitSubject, Count: migrate.Unknown},
			{Kind: migrate.Delete, Subject: removeSubject, Count: int64(len(present))},
		},
		RewritesState: true,
	}, nil
}

func applySplit(
	ctx context.Context,
	env migrate.Env,
	cp *migrate.Checkpoints,
) (
	counts migrate.Counts,
	err error,
) {
	copies, err := inventory(ctx, env.Home)
	if err != nil {
		return nil, err
	}
	for _, c := range copies {
		if err := copyOnce(ctx, env, cp, c); err != nil {
			return nil, err
		}
	}
	return removeSources(ctx, env)
}

func copyOnce(
	ctx context.Context,
	env migrate.Env,
	cp *migrate.Checkpoints,
	c splitCopy,
) (
	err error,
) {
	if cp.Done(c.key()) {
		return nil
	}
	rows, err := copyTable(ctx, env.Home, c)
	if err != nil {
		return err
	}
	env.Log.InfoContext(ctx, splitScope+": copied a table", "source", c.source, "table", c.table, "target", c.target, "rows", rows)
	return cp.Mark(c.key(), migrate.Counts{c.table: rows})
}
