package splitviewdb

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

const (
	Subject       = "state/view.db and the agent stores → one store per owner"
	removeSubject = "merged agent stores, kept in the backup"
)

func Impl() (
	impl apply.Routine,
) {
	return apply.Routine{Apply: applySplit}
}

func Plan(
	_ context.Context,
	env migratestep.Env,
) (
	plan change.Plan,
	err error,
) {
	present, err := location.PresentIn(env.Home, location.Sources())
	if err != nil || len(present) == 0 {
		return change.Plan{}, err
	}
	released, err := location.PresentIn(env.Home, location.ReleasedSources())
	if err != nil {
		return change.Plan{}, err
	}
	actions := []change.Action{{Kind: change.Convert, Subject: Subject, Count: change.Unknown}}
	if len(released) > 0 {
		actions = append(actions, change.Action{Kind: change.Delete, Subject: removeSubject, Count: int64(len(released))})
	}
	return change.Plan{Actions: actions, RewritesState: true}, nil
}

func applySplit(
	ctx context.Context,
	env migratestep.Env,
	cp *savepoint.Checkpoints,
) (
	counts migratetally.Counts,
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
	return location.RemoveSources(ctx, env, location.ReleasedSources())
}

func copyOnce(
	ctx context.Context,
	env migratestep.Env,
	cp *savepoint.Checkpoints,
	c Copy,
) (
	err error,
) {
	if cp.Done(c.Key()) {
		return nil
	}
	rows, err := CopyTable(ctx, env.Home, c, env.Report)
	if err != nil {
		return err
	}
	env.Log.InfoContext(ctx, splitScope+": copied a table", "source", c.Source, "table", c.Table, "target", c.Target, "rows", rows)
	return cp.Mark(c.Key(), migratetally.Counts{c.Table: rows})
}
