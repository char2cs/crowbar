package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/ownership"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chain"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoff"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoffscan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacyhome"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/move"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func handoffStep(
	snapshots snapshot.Source,
	chats ownership.Chats,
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
		read, err := snapshots.Snapshot(ctx, env.Home)
		if err != nil {
			return nil, err
		}
		rows := legacyhome.NewRows(env.Home)
		sources := handoff.Sources{
			Records:    handoffscan.Snapshot{Home: read.Home},
			Placements: handoffscan.Snapshot{Home: read.Home},
			Ledger:     rows,
			Store:      args.Handoff,
		}
		return chain.Of(handoff.Impl(sources), move.Impl(snapshots, chats, rows, args.Moves)).Apply(ctx, env, cp)
	}}
}
