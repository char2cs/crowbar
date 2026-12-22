package legacymove

import (
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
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
	rows []ledgerrow.Row,
	decode func(body []byte) (M, bool),
	phase func(move M) string,
	requestID func(move M) string,
) (
	pending M,
	found bool,
) {
	for _, row := range rows {
		if row.Kind != ledgerrow.KindMove {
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
	rows []ledgerrow.Row,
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
