package migration

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/drop"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/owneronly"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/folder"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/pendingplan/pending"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/thread"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/space"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/retirelegacy"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/splitviewdb"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/terminal"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/threaddata"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	migratesession "github.com/char2cs/crowbar/api/internal/core/migrate/session"
)

func Begin(
	ctx context.Context,
	h home.Home,
	opts migrateapply.Options,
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
	impls migrateapply.Routines,
) {
	return migrateapply.Routines{
		catalog.LedgerLayout: {Apply: catalog.RecordLayout},
		catalog.ChatLedger:   chatledger.Impl(),
		catalog.RetireLegacy: retirelegacy.Impl(retireLedger()),
		catalog.OwnerOnly:    {Apply: owneronly.Apply},
		catalog.Layout:       {Apply: catalog.RecordLayout},
	}
}

func Impls(
	args ImplArgs,
) (
	impls migrateapply.Routines,
) {
	return ImplsOver(args, NewLegacySources())
}

func ImplsOver(
	args ImplArgs,
	legacy LegacySources,
) (
	impls migrateapply.Routines,
) {
	snapshots, chats := legacy.Snapshots, legacy.Chats
	impls = PreOpenImpls()
	impls[catalog.Spaces] = space.Impl(snapshots, args.Spaces)
	impls[catalog.Folders] = chained(
		folder.Impl(snapshots, chats, args.Folders),
		pending.Impl(snapshots, chats, args.Pending, args.Clock),
	)
	impls[catalog.Threads] = thread.Impl(snapshots, chats, args.Threads)
	impls[catalog.SplitViewDB] = chained(splitviewdb.Impl(), terminal.Impl(args.Terminals))
	impls[catalog.ThreadData] = threaddata.Impl(migrateapply.Options{}.WithDefaults().Flush)
	impls[catalog.HandOff] = handoffStep(legacy, args)
	impls[catalog.Drop] = drop.Impl(legacy.Operations, args.Drop)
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
