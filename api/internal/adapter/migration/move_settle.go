package migration

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func pendingMove[M any](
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
		if handoffMoveOpen(phase(move)) {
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

func pendingLegacyMove(
	rows []ledger.Row,
) (
	pending moveLegacy,
	found bool,
) {
	return pendingMove(
		rows,
		decodeLegacyMove,
		func(move moveLegacy) string { return move.Phase },
		func(move moveLegacy) string { return move.RequestID },
	)
}
