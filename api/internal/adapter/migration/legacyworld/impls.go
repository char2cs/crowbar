package legacyworld

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chain"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/data"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/drop"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/folder"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/handoff"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/move"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/pending"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/space"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/split"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/step"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/thread"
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
	impls[step.Spaces] = space.Impl(w, opener[migration.SpaceSession]{s.Space})
	impls[step.Folders] = chain.Of(
		folder.Impl(w, w, opener[migration.FolderSession]{s.Folder}),
		pending.Impl(w, w, opener[migration.PendingSession]{s.Pending}, s.Clock),
	)
	impls[step.Threads] = thread.Impl(w, w, opener[migration.ThreadSession]{s.Thread})
	impls[step.SplitViewDB] = split.Impl()
	impls[step.ThreadData] = data.Impl()
	impls[step.HandOff] = chain.Of(
		handoff.Impl(handoff.Sources{Records: w.records, Placements: w.trees, Ledger: w, Store: s.Handoff}),
		move.Impl(w, w, w, s.Moves),
	)
	impls[step.Drop] = drop.Impl(w, opener[migration.DropSession]{s.Drop})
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
