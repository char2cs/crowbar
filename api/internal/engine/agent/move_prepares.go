package agent

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

type movePrepares func(move transcript.AliasLedgerMove) string

func (m movePrepares) PrepareOf(
	move transcript.AliasLedgerMove,
) string {
	return m(move)
}

func movePrepare(
	move transcript.AliasLedgerMove,
) string {
	return move.Prepare
}
