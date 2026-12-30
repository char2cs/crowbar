package relay

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
)

func NewLedgerWatch(
	changed func(threadID string),
) func(
	threadID string,
	rows []ledger.Row,
	st ledger.State,
) {
	return func(
		threadID string,
		rows []ledger.Row,
		_ ledger.State,
	) {
		if slices.ContainsFunc(rows, movesAChat) {
			changed(threadID)
		}
	}
}

func movesAChat(
	row ledger.Row,
) bool {
	silent := []ledger.Kind{ledger.KindToolCall, ledger.KindSessionBound, ledger.KindRunnerStarted}
	return !slices.Contains(silent, row.Kind)
}
