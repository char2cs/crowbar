package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoff"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoff/scan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/thread/move"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func handoffStep(
	legacy LegacySources,
	args ImplArgs,
) (
	impl apply.Routine,
) {
	return apply.Routine{Apply: func(
		ctx context.Context,
		env migratestep.Env,
		cp *savepoint.Checkpoints,
	) (
		tally.Counts,
		error,
	) {
		live, err := location.Live(env.Home)
		if err != nil || !live {
			return nil, err
		}
		read, err := legacy.Snapshots.Snapshot(ctx, env.Home)
		if err != nil {
			return nil, err
		}
		rows := legacy.Ledger(env.Home)
		sources := handoff.Sources{
			Records:    scan.Snapshot{Home: read.Home},
			Placements: scan.Snapshot{Home: read.Home},
			Ledger:     rows,
			Store:      args.Handoff,
		}
		return chained(handoff.Impl(sources), move.Impl(legacy.Snapshots, legacy.Chats, rows, args.Moves)).Apply(ctx, env, cp)
	}}
}
