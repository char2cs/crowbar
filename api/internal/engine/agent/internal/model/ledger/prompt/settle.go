package prompt

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func EndCompaction(
	st ledger.State,
) (
	[]ledgerrow.Row,
	error,
) {
	return ledger.EndCompaction(st)
}

func EndTurn(
	st ledger.State,
	status ledgerturn.Status,
	reason string,
) (
	[]ledgerrow.Row,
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
	[]ledgerrow.Row,
	error,
) {
	return ledger.ResolveAsk(st, askID, resolution, optionIDs)
}

func Settle(
	st ledger.State,
	match func(Prompt) bool,
	reason string,
) (
	[]ledgerrow.Row,
	error,
) {
	return ledger.Settle(st, match, reason)
}

func SettleConsumed(
	st ledger.State,
	match func(Prompt) bool,
	reason string,
) (
	[]ledgerrow.Row,
	error,
) {
	return ledger.SettleConsumed(st, match, reason)
}

func SettleOrphaned(
	st ledger.State,
	live func(runnerID string) bool,
) (
	[]ledgerrow.Row,
	error,
) {
	return ledger.SettleOrphaned(st, live)
}

func TakeBack(
	st ledger.State,
	requestID string,
	takeBack string,
) (
	[]ledgerrow.Row,
	error,
) {
	return ledger.TakeBack(st, requestID, takeBack)
}

func TakeBackTurn(
	running ledgerturn.Turn,
	takeBack string,
) (
	ledgerrow.Row,
	error,
) {
	return ledgerrow.NewRow(ledgerrow.KindTurnEnded, running.ID, "", ledgerturn.Ended{
		Status: string(ledgerturn.StatusInterrupted), Reason: ReasonRetracted, RunnerID: running.RunnerID, TakeBack: takeBack,
	})
}
