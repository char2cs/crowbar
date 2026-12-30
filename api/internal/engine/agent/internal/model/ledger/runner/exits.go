package runner

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerrunner "github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
)

func Announce(
	st ledger.State,
	provider string,
	sessionID string,
	owner string,
	relayID string,
	servers []string,
) (
	[]ledgerrow.Row,
	error,
) {
	return ledger.Announce(st, provider, sessionID, owner, relayID, servers)
}

func AnnounceCleared(
	st ledger.State,
	provider string,
	sessionID string,
) (
	[]ledgerrow.Row,
	error,
) {
	return ledger.AnnounceCleared(st, provider, sessionID)
}

func Exit(
	st ledger.State,
	e ledgerrunner.Exited,
	reason string,
) (
	[]ledgerrow.Row,
	error,
) {
	return ledger.Exit(st, e, reason)
}

func Leave(
	st ledger.State,
	runnerID string,
	command func(text string) bool,
) (
	[]ledgerrow.Row,
	error,
) {
	return ledger.Leave(st, runnerID, command)
}

func Lose(
	st ledger.State,
	provider string,
	sessionID string,
	reason string,
	runnerID string,
) (
	[]ledgerrow.Row,
	error,
) {
	return ledger.Lose(st, provider, sessionID, reason, runnerID)
}

func MoveAway(
	st ledger.State,
	provider string,
	sessionID string,
	toChat string,
	runnerID string,
) (
	[]ledgerrow.Row,
	error,
) {
	return ledger.MoveAway(st, provider, sessionID, toChat, runnerID)
}

func Stop(
	st ledger.State,
	diff string,
	interrupted string,
	reason string,
) (
	[]ledgerrow.Row,
	error,
) {
	return ledger.Stop(st, diff, interrupted, reason)
}

func Stopping(
	st ledger.State,
	cause string,
) (
	rows []ledgerrow.Row,
	err error,
) {
	return ledger.Stopping(st, cause)
}

func Halt(
	st ledger.State,
	diff string,
	cause string,
) (
	[]ledgerrow.Row,
	error,
) {
	return ledger.Halt(st, diff, cause)
}
