package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func handoffStep(
	snapshots *LegacySpaceSource,
	chats *LegacyFolderChats,
	args ImplArgs,
) (
	impl migrate.Impl,
) {
	return migrate.Impl{Apply: func(
		ctx context.Context,
		env migrate.Env,
		cp *migrate.Checkpoints,
	) (
		migrate.Counts,
		error,
	) {
		live, err := legacyImportLive(env.Home)
		if err != nil || !live {
			return nil, err
		}
		snapshot, err := snapshots.Snapshot(ctx, env.Home)
		if err != nil {
			return nil, err
		}
		rows := NewLedgerRows(env.Home)
		sources := HandoffSources{
			Records:    handoffSnapshot{home: snapshot.Home},
			Placements: handoffSnapshot{home: snapshot.Home},
			Ledger:     rows,
			Store:      args.Handoff,
		}
		return chainImpls(HandoffImpl(sources), MoveImpl(snapshots, chats, rows, args.Moves)).Apply(ctx, env, cp)
	}}
}
