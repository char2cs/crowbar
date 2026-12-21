package runner

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func Announce(
	st ledger.State,
	provider string,
	sessionID string,
	owner string,
	relayID string,
	servers []string,
) (
	[]ledger.Row,
	error,
) {
	return ledger.Announce(st, provider, sessionID, owner, relayID, servers)
}

func AnnounceCleared(
	st ledger.State,
	provider string,
	sessionID string,
) (
	[]ledger.Row,
	error,
) {
	return ledger.AnnounceCleared(st, provider, sessionID)
}

func Exit(
	st ledger.State,
	e ledger.RunnerExited,
	reason string,
) (
	[]ledger.Row,
	error,
) {
	return ledger.Exit(st, e, reason)
}

func Leave(
	st ledger.State,
	runnerID string,
	command func(text string) bool,
) (
	[]ledger.Row,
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
	[]ledger.Row,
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
	[]ledger.Row,
	error,
) {
	return ledger.MoveAway(st, provider, sessionID, toChat, runnerID)
}

func Stop(
	st ledger.State,
	diff string,
	interrupted string,
) (
	[]ledger.Row,
	error,
) {
	return ledger.Stop(st, diff, interrupted)
}

func Stopping(
	st ledger.State,
) (
	rows []ledger.Row,
	err error,
) {
	return ledger.Stopping(st)
}
