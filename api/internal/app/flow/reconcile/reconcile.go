package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/lease"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/operation"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/placement"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/relocation"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/deleted"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/detachment"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/expiry"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/retrial"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/stored"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/stored/lookup"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/stored/step"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/tracking"
	trackingport "github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/tracking/port"
)

func New(
	deps Deps,
) Flows {
	removals := NewStoredRemovals(
		deps.Unfinished,
		deps.Attempts,
		deps.Settler,
		deps.LapseFolders,
		deps.Threads,
		deps.Remover,
		deps.Runner,
		deps.Starter,
		deps.Intents,
	)
	lapses := expiry.New(deps.Stopped, deps.LapseFolders, deps.Threads, deps.Spaces, deps.Minter)
	follower := newFollower(deps, lapses)
	return Flows{
		Follow:   follower,
		Boot:     newBoot(deps, removals, follower.DetachGone, lapses.Sweep),
		Resume:   retrial.New(deps.LapseFolders, deps.Operations, deps.Attempts, deps.Settler, deps.Retrier, deps.RetryThreads),
		Removals: removals,
	}
}

func NewStoredRemovals(
	operations lookup.StoredOperations,
	attempts lookup.StoredAttempts,
	settler step.StoredSettler,
	folders lookup.StoredFolders,
	threads lookup.StoredThreads,
	remover interface {
		Delete(
			ctx context.Context,
			id string,
		) (
			[]string,
			error,
		)
	},
	runner step.StoredRunner,
	starter step.StoredStarter,
	intents lookup.StoredIntents,
) stored.Removals {
	return stored.New(operations, attempts, settler, folders, threads, remover, runner, starter, intents)
}

func newFollower(
	deps Deps,
	lapses trackingport.LapseExpiry,
) tracking.Reconcile {
	return tracking.New(
		deps.Bus,
		lapses,
		struct {
			detachment.PathSpaces
			detachment.PathFolders
			detachment.PathStat
		}{deps.Spaces, deps.PathFolders, deps.Paths},
		struct {
			deleted.ThreadOperations
			deleted.ThreadCancel
			deleted.ThreadPlacement
			deleted.ThreadCreates
			deleted.ThreadAttempts
			detachment.PathFolders
			deleted.ThreadRows
			detachment.PathStat
		}{deps.ThreadOperations, deps.ThreadCancel, deps.Rows, deps.LapseOperations, deps.Attempts, deps.PathFolders, deps.FailedRows, deps.Paths},
		deps.Decorations,
		deps.Terminals,
		deps.Working,
	)
}

func newBoot(
	deps Deps,
	removals stored.Removals,
	paths func(ctx context.Context) error,
	stopped func(ctx context.Context) error,
) bootstrap.Boot {
	operations := operation.New(
		deps.Unfinished,
		deps.LapseOperations,
		deps.Attempts,
		deps.Settler,
		deps.Deletions,
		deps.Threads,
		deps.Setup,
		deps.Minter,
		deps.LapseFolders,
		deps.Owners,
		removals,
		deps.Recovery,
	)
	return bootstrap.New(
		lease.New(deps.Orphans, deps.Leases),
		relocation.New(deps.Recovery, deps.Spaces, deps.LapseFolders, deps.Relocator, deps.Threads),
		placement.New(deps.Spaces, deps.LapseFolders, deps.ThreadList, deps.Operations, deps.Locator, deps.Rows, deps.Working),
		operations,
		stopped,
		paths,
		deps.Extensions,
		deps.Removals,
		deps.Outbox,
	)
}
