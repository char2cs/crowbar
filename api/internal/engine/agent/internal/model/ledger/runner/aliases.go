package runner

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	ledgerrunner "github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/session"
)

const (
	CauseAssigned = session.CauseAssigned
	CauseCleared  = session.CauseCleared
)

type Move = move.Move

type Withdrawal = move.Withdrawal

const (
	MoveApplying  = move.Applying
	MoveCancelled = move.Cancelled
	MoveRequested = move.Requested
)

type (
	ExitRecord = ledgerrunner.Exit
	Exited     = ledgerrunner.Exited
	Started    = ledgerrunner.Started
)
