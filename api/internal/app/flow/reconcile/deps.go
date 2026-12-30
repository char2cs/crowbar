package reconcile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/lease"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/operation/settlement"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/operation/survey"
	placeport "github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/placement/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/relocation"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/deleted"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/detachment"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/expiry"
	retrialport "github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/retrial/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/stored/lookup"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/stored/step"
	trackingport "github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/tracking/port"

	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Deps struct {
	Bus             trackingport.Bus
	Spaces          detachment.PathSpaces
	PathFolders     detachment.PathFolders
	Paths           detachment.PathStat
	Stopped         expiry.Operations
	LapseOperations interface {
		Get(
			ctx context.Context,
			id string,
		) (
			*domainoperation.Operation,
			error,
		)
	}
	LapseFolders expiry.Folders
	Threads      expiry.Threads
	ThreadList   placeport.BootPlaceThreads
	Minter       interface {
		Create(
			ctx context.Context,
			spec agent.ThreadSpec,
		) (
			agent.Thread,
			error,
		)
		Fail(
			ctx context.Context,
			id string,
			reason string,
		) (
			agent.Thread,
			error,
		)
	}
	Remover interface {
		Delete(
			ctx context.Context,
			id string,
		) (
			[]string,
			error,
		)
	}
	Relocator        relocation.BootMoveThreads
	Recovery         settlement.BootOpRecover
	Setup            settlement.BootOpSetup
	ThreadOperations deleted.ThreadOperations
	ThreadCancel     deleted.ThreadCancel
	Decorations      trackingport.RemovedDecorations
	Terminals        trackingport.RemovedTerminals
	Working          threadview.Working
	Orphans          lease.BootLeaseOrphans
	Leases           lease.BootLeaseHeld
	Operations       retrialport.RetryOperations
	Locator          placeport.BootPlaceLocator
	Rows             placeport.BootPlaceRows
	Unfinished       lookup.StoredOperations
	Attempts         lookup.StoredAttempts
	Settler          settlement.BootOpSettler
	Deletions        settlement.BootOpDeletions
	Owners           survey.BootOpOwners
	Starter          step.StoredStarter
	Intents          lookup.StoredIntents
	Runner           step.StoredRunner
	Retrier          retrialport.RetryRunner
	RetryThreads     retrialport.RetryThreads
	FailedRows       deleted.ThreadRows
	Extensions       func(ctx context.Context) error
	Removals         func(ctx context.Context) error
	Outbox           func(ctx context.Context) error
}
