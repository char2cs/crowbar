package relocate

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
)

type movePrepares func(move runner.Move) string

func (m movePrepares) PrepareOf(
	move runner.Move,
) string {
	return m(move)
}

func movePrepare(
	move runner.Move,
) string {
	return move.Prepare
}
