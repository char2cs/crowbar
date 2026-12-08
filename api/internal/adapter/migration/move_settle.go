package migration

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func pendingLegacyMove(
	rows []ledger.Row,
) (
	pending moveLegacy,
	found bool,
) {
	for _, row := range rows {
		if row.Kind != ledger.KindMove {
			continue
		}
		move, ok := decodeLegacyMove(row.Body)
		if !ok {
			continue
		}
		if handoffMoveOpen(move.Phase) {
			pending, found = move, true
			continue
		}
		if found && pending.RequestID == move.RequestID {
			pending, found = moveLegacy{}, false
		}
	}
	return pending, found
}
