package legacymove

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

const (
	handoffMoveRequested = "requested"
	handoffMoveApplying  = "applying"
)

func Open(
	phase string,
) (
	open bool,
) {
	return phase == handoffMoveRequested || phase == handoffMoveApplying
}

func Pending[M any](
	rows []ledger.Row,
	decode func(body []byte) (M, bool),
	phase func(move M) string,
	requestID func(move M) string,
) (
	pending M,
	found bool,
) {
	for _, row := range rows {
		if row.Kind != ledger.KindMove {
			continue
		}
		move, ok := decode(row.Body)
		if !ok {
			continue
		}
		if Open(phase(move)) {
			pending, found = move, true
			continue
		}
		if found && requestID(pending) == requestID(move) {
			var zero M
			pending, found = zero, false
		}
	}
	return pending, found
}

func PendingDecoded(
	rows []ledger.Row,
) (
	pending Decoded,
	found bool,
) {
	return Pending(
		rows,
		Decode,
		func(move Decoded) string { return move.Phase },
		func(move Decoded) string { return move.RequestID },
	)
}
