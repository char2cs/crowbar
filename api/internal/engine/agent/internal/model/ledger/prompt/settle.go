package prompt

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func EndCompaction(
	st ledger.State,
) (
	[]ledger.Row,
	error,
) {
	return ledger.EndCompaction(st)
}

func EndTurn(
	st ledger.State,
	status ledger.TurnStatus,
	reason string,
) (
	[]ledger.Row,
	error,
) {
	return ledger.EndTurn(st, status, reason)
}

func ResolveAsk(
	st ledger.State,
	askID string,
	resolution string,
	optionIDs []string,
) (
	[]ledger.Row,
	error,
) {
	return ledger.ResolveAsk(st, askID, resolution, optionIDs)
}

func Settle(
	st ledger.State,
	match func(Prompt) bool,
	reason string,
) (
	[]ledger.Row,
	error,
) {
	return ledger.Settle(st, match, reason)
}

func SettleConsumed(
	st ledger.State,
	match func(Prompt) bool,
	reason string,
) (
	[]ledger.Row,
	error,
) {
	return ledger.SettleConsumed(st, match, reason)
}

func SettleOrphaned(
	st ledger.State,
	live func(runnerID string) bool,
) (
	[]ledger.Row,
	error,
) {
	return ledger.SettleOrphaned(st, live)
}
