package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

func LedgerResolveAsk(
	st ledger.State,
	askID,
	resolution string,
	optionIDs []string,
) (
	[]ledger.Row,
	error,
) {
	return ledger.ResolveAsk(st, askID, resolution, optionIDs)
}
