package agent

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type movePrepares func(move ledger.Move) string

func (m movePrepares) PrepareOf(
	move ledger.Move,
) string {
	return m(move)
}

func movePrepare(
	move ledger.Move,
) string {
	return move.Prepare
}
