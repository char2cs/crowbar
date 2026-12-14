package migration

import (
	"context"
	"fmt"
	"slices"

	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func Begin(
	ctx context.Context,
	h home.Home,
	opts migrate.Options,
) (
	*migrate.Session,
	error,
) {
	cat, err := Catalog()
	if err != nil {
		return nil, err
	}
	opts.Explain = storesqlite.Explain
	session, err := migrate.Begin(ctx, h, cat, opts)
	if err != nil {
		return nil, fmt.Errorf("migration: begin: %w", err)
	}
	return session, nil
}

func PreOpenImpls() (
	impls migrate.Impls,
) {
	return migrate.Impls{
		StepLedgerLayout: {Apply: recordLayout},
		StepChatLedger:   Impl(),
		StepRetireLegacy: RetireImpl(),
		StepOwnerOnly:    {Apply: narrowOwnerOnly},
		StepLayout:       {Apply: recordLayout},
	}
}

func Impls(
	args ImplArgs,
) (
	impls migrate.Impls,
) {
	snapshots, chats := NewLegacySpaceSource(), NewLegacyFolderChats()
	impls = PreOpenImpls()
	impls[StepSpaces] = SpacesImpl(snapshots, args.Spaces)
	impls[StepFolders] = chainImpls(
		FoldersImpl(snapshots, chats, args.Folders),
		PendingImpl(snapshots, chats, args.Pending, args.Clock),
	)
	impls[StepThreads] = ThreadsImpl(snapshots, chats, args.Threads)
	impls[StepSplitViewDB] = chainImpls(SplitImpl(), TerminalImpl(args.Terminals))
	impls[StepThreadData] = ThreadDataImpl()
	impls[StepHandOff] = handoffStep(snapshots, chats, args)
	impls[StepDrop] = DropImpl(NewLegacyDropSource(), args.Drop)
	return impls
}

func Implemented(
	number int,
) (
	implemented bool,
) {
	_, preOpen := PreOpenImpls()[number]
	return preOpen || slices.Contains(importSteps(), number)
}

func recordLayout(
	context.Context,
	migrate.Env,
	*migrate.Checkpoints,
) (
	migrate.Counts,
	error,
) {
	return nil, nil
}
