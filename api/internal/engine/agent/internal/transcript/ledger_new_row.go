package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

func LedgerNewRow[B any](
	kind ledger.Kind,
	turnID,
	scope string,
	body B,
) (
	ledger.Row,
	error,
) {
	return ledger.NewRow(kind, turnID, scope, body)
}
