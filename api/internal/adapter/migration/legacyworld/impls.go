package legacyworld

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/drop"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoff"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/folder"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/pendingplan/pending"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/thread"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/thread/move"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/space"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/splitviewdb"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/threaddata"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
)

type Sessions struct {
	Space   migration.SpaceSession
	Folder  migration.FolderSession
	Pending migration.PendingSession
	Thread  migration.ThreadSession
	Drop    migration.DropSession
	Handoff migration.HandoffStore
	Moves   move.Threads
	Clock   pending.Clock
}

func (w World) Impls(
	s Sessions,
) (
	impls apply.Routines,
) {
	impls = migration.Impls(migration.ImplArgs{})
	impls[catalog.Spaces] = space.Impl(w, opener[migration.SpaceSession]{s.Space})
	impls[catalog.Folders] = migration.Chained(
		folder.Impl(w, w, opener[migration.FolderSession]{s.Folder}),
		pending.Impl(w, w, opener[migration.PendingSession]{s.Pending}, s.Clock),
	)
	impls[catalog.Threads] = thread.Impl(w, w, opener[migration.ThreadSession]{s.Thread})
	impls[catalog.SplitViewDB] = splitviewdb.Impl()
	impls[catalog.ThreadData] = threaddata.Impl()
	impls[catalog.HandOff] = migration.Chained(
		handoff.Impl(handoff.Sources{Records: w.records, Placements: w.trees, Ledger: w, Store: s.Handoff}),
		move.Impl(w, w, w, s.Moves),
	)
	impls[catalog.Drop] = drop.Impl(w, opener[migration.DropSession]{s.Drop})
	return impls
}

type opener[S any] struct {
	session S
}

func (o opener[S]) Open(
	context.Context,
	home.Home,
) (
	S,
	error,
) {
	return o.session, nil
}
