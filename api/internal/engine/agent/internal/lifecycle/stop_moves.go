package lifecycle

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

type StopMoves interface {
	CancelPending(
		st transcript.AliasLedgerState,
		reason string,
	) (
		[]transcript.AliasLedgerRow,
		error,
	)
}
