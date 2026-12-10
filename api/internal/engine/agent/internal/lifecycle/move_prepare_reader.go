package lifecycle

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

type MovePrepareReader func(move transcript.AliasLedgerMove) string

func (r MovePrepareReader) PrepareOf(
	move transcript.AliasLedgerMove,
) string {
	return r(move)
}

func MovePrepareOfLedger(
	move transcript.AliasLedgerMove,
) string {
	return move.Prepare
}
