package migration

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chain"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/data"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/drop"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/folder"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/narrow"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/pending"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/retire"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/source"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/space"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/split"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/step"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/terminal"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/thread"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	migratesession "github.com/char2cs/crowbar/api/internal/core/migrate/session"
	migratesetting "github.com/char2cs/crowbar/api/internal/core/migrate/setting"
)

func Begin(
	ctx context.Context,
	h home.Home,
	opts migratesetting.Options,
) (
	*migratesession.Session,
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
	impls migrateapply.Impls,
) {
	return migrateapply.Impls{
		step.LedgerLayout: {Apply: catalog.RecordLayout},
		step.ChatLedger:   chatledger.Impl(),
		step.RetireLegacy: retire.Impl(),
		step.OwnerOnly:    {Apply: narrow.Apply},
		step.Layout:       {Apply: catalog.RecordLayout},
	}
}

func Impls(
	args ImplArgs,
) (
	impls migrateapply.Impls,
) {
	snapshots, chats := source.NewSpace(), source.NewFolderChats()
	impls = PreOpenImpls()
	impls[step.Spaces] = space.Impl(snapshots, args.Spaces)
	impls[step.Folders] = chain.Of(
		folder.Impl(snapshots, chats, args.Folders),
		pending.Impl(snapshots, chats, args.Pending, args.Clock),
	)
	impls[step.Threads] = thread.Impl(snapshots, chats, args.Threads)
	impls[step.SplitViewDB] = chain.Of(split.Impl(), terminal.Impl(args.Terminals))
	impls[step.ThreadData] = data.Impl()
	impls[step.HandOff] = handoffStep(snapshots, chats, args)
	impls[step.Drop] = drop.Impl(source.NewDrop(), args.Drop)
	return impls
}

func Implemented(
	number int,
) (
	implemented bool,
) {
	_, preOpen := PreOpenImpls()[number]
	return preOpen || slices.Contains(catalog.ImportSteps(), number)
}
