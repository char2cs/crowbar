package split

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

const (
	Subject       = "state/view.db and the agent stores → one store per owner"
	removeSubject = "merged agent stores, kept in the backup"
)

func Impl() (
	impl migrate.Impl,
) {
	return migrate.Impl{Apply: applySplit}
}

func Plan(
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
	released, err := presentIn(env.Home, place.ReleasedSources())
	if err != nil {
		return migrate.Plan{}, err
	}
	actions := []migrate.Action{{Kind: migrate.Convert, Subject: Subject, Count: migrate.Unknown}}
	if len(released) > 0 {
		actions = append(actions, migrate.Action{Kind: migrate.Delete, Subject: removeSubject, Count: int64(len(released))})
	}
	return migrate.Plan{Actions: actions, RewritesState: true}, nil
}

func applySplit(
	ctx context.Context,
	env migrate.Env,
	cp *migrate.Checkpoints,
) (
	counts migrate.Counts,
	err error,
) {
	copies, err := Inventory(ctx, env.Home)
	if err != nil {
		return nil, err
	}
	for _, c := range copies {
		if err := copyOnce(ctx, env, cp, c); err != nil {
			return nil, err
		}
	}
	return RemoveSources(ctx, env, place.ReleasedSources())
}

func copyOnce(
	ctx context.Context,
	env migrate.Env,
	cp *migrate.Checkpoints,
	c Copy,
) (
	err error,
) {
	if cp.Done(c.Key()) {
		return nil
	}
	rows, err := CopyTable(ctx, env.Home, c)
	if err != nil {
		return err
	}
	env.Log.InfoContext(ctx, splitScope+": copied a table", "source", c.Source, "table", c.Table, "target", c.Target, "rows", rows)
	return cp.Mark(c.Key(), migrate.Counts{c.Table: rows})
}
