package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

const (
	LedgerKindMove      = ledger.KindMove
	LedgerMoveRequested = ledger.MoveRequested
	LedgerMoveApplying  = ledger.MoveApplying
	LedgerMoveCancelled = ledger.MoveCancelled
)

var LedgerErrMoveWaits = ledger.ErrMoveWaits
