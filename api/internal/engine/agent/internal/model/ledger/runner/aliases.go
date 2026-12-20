package runner

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

const (
	CauseAssigned = ledger.CauseAssigned
	CauseCleared  = ledger.CauseCleared
)

type Move = ledger.Move

const (
	MoveApplying  = ledger.MoveApplying
	MoveCancelled = ledger.MoveCancelled
	MoveRequested = ledger.MoveRequested
)

type (
	RunnerExit    = ledger.RunnerExit
	RunnerExited  = ledger.RunnerExited
	RunnerStarted = ledger.RunnerStarted
)
