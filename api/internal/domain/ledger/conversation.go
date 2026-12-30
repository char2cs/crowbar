package ledger

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/session"
)

func Assign(
	st State,
	provider,
	sessionID string,
) (
	ledgerrow.Row,
	error,
) {
	body := session.Bound{Provider: provider, SessionID: sessionID, Cause: session.CauseAssigned}
	if c, ok := st.Conversation(provider); ok {
		body.Previous = c.SessionID
		untouchedFresh := c.Cause == session.CauseFresh && !c.Turned
		if c.State == conversation.Lost || untouchedFresh {
			body.Cause = session.CauseFresh
		}
	}
	return ledgerrow.NewRow(ledgerrow.KindSessionBound, "", "", body)
}

func Announce(
	st State,
	provider,
	sessionID,
	owner,
	relayID string,
	servers []string,
) (
	[]ledgerrow.Row,
	error,
) {
	return announce(st, provider, sessionID, owner, relayID, servers, session.CauseAnnounced)
}

func AnnounceCleared(
	st State,
	provider,
	sessionID string,
) (
	[]ledgerrow.Row,
	error,
) {
	return announce(st, provider, sessionID, "", "", nil, session.CauseCleared)
}

func announce(
	st State,
	provider,
	sessionID,
	owner,
	relayID string,
	servers []string,
	cause string,
) (
	[]ledgerrow.Row,
	error,
) {
	c, ok := st.Conversation(provider)
	if ok && c.BindsSession(sessionID) {
		return nil, nil
	}
	holds := ok && c.Resumable()
	if owner != "" && holds {
		r, err := ledgerrow.NewRow(ledgerrow.KindMarker, "", "", marker.Marker{Kind: marker.SessionConflict, Detail: sessionID, Owner: owner})
		return []ledgerrow.Row{r}, err
	}
	bound := session.Bound{Provider: provider, SessionID: sessionID, Cause: cause, RelayID: relayID, MCPServers: servers}
	if owner != "" {
		bound.Cause, bound.From = session.CauseMoved, owner
	}
	if ok && c.SessionID != sessionID {
		bound.Previous = c.SessionID
	}
	r, err := ledgerrow.NewRow(ledgerrow.KindSessionBound, "", "", bound)
	if err != nil || !holds {
		return []ledgerrow.Row{r}, err
	}
	m, err := ledgerrow.NewRow(ledgerrow.KindMarker, "", "", marker.Marker{Kind: marker.SessionChanged, Detail: sessionID})
	return []ledgerrow.Row{r, m}, err
}

func Lose(
	st State,
	provider,
	sessionID,
	reason,
	runnerID string,
) (
	[]ledgerrow.Row,
	error,
) {
	return lose(st, session.Lost{Provider: provider, SessionID: sessionID, Reason: reason}, runnerID)
}

func MoveAway(
	st State,
	provider,
	sessionID,
	toChat,
	runnerID string,
) (
	[]ledgerrow.Row,
	error,
) {
	return lose(st, session.Lost{Provider: provider, SessionID: sessionID, Reason: session.ReasonMovedAway, MovedTo: toChat}, runnerID)
}

func lose(
	st State,
	body session.Lost,
	runnerID string,
) (
	[]ledgerrow.Row,
	error,
) {
	if c, ok := st.Conversation(body.Provider); !ok || !c.BindsSession(body.SessionID) {
		return nil, nil
	}
	lost, err := ledgerrow.NewRow(ledgerrow.KindSessionLost, "", "", body)
	if err != nil {
		return nil, err
	}
	settled, err := SettleCarried(st, runnerID, prompt.ReasonSessionLost)
	return append([]ledgerrow.Row{lost}, settled...), err
}
