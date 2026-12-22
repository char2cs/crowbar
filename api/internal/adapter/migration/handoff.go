package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chain"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoff"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoffscan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/move"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/source"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func handoffStep(
	snapshots *source.Space,
	chats *source.FolderChats,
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
		live, err := place.Live(env.Home)
		if err != nil || !live {
			return nil, err
		}
		snapshot, err := snapshots.Snapshot(ctx, env.Home)
		if err != nil {
			return nil, err
		}
		rows := source.NewRows(env.Home)
		sources := handoff.Sources{
			Records:    handoffscan.Snapshot{Home: snapshot.Home},
			Placements: handoffscan.Snapshot{Home: snapshot.Home},
			Ledger:     rows,
			Store:      args.Handoff,
		}
		return chain.Of(handoff.Impl(sources), move.Impl(snapshots, chats, rows, args.Moves)).Apply(ctx, env, cp)
	}}
}
