package ledger

import (
	"cmp"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	ledgerask "github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/session"
	ledgershell "github.com/char2cs/crowbar/api/internal/domain/ledger/shell"
	ledgersubagent "github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

const unansweredDetail = "The agent exited before it answered."

func EndTurn(
	st State,
	status turn.Status,
	reason string,
) (
	[]ledgerrow.Row,
	error,
) {
	t, ok := st.RunningTurn()
	if !ok {
		return nil, nil
	}
	r, err := ledgerrow.NewRow(ledgerrow.KindTurnEnded, t.ID, "", turn.Ended{Status: string(status), Reason: reason, RunnerID: t.RunnerID})
	return []ledgerrow.Row{r}, err
}

func EndTurnOf(
	st State,
	runnerID,
	providerTurnID string,
	end turn.Ended,
) (
	string,
	[]ledgerrow.Row,
	bool,
	error,
) {
	turnID, running, closed := st.turns.Of(runnerID, providerTurnID)
	if closed {
		return turnID, nil, false, nil
	}
	end.RunnerID = runnerID
	r, err := ledgerrow.NewRow(ledgerrow.KindTurnEnded, turnID, "", end)
	return turnID, []ledgerrow.Row{r}, running, err
}

func FailTurnOf(
	st State,
	runnerID,
	providerTurnID string,
	fail turn.Failed,
) (
	r ledgerrow.Row,
	running,
	fresh bool,
	err error,
) {
	turnID, running, closed := st.turns.Of(runnerID, providerTurnID)
	r, err = ledgerrow.NewRow(ledgerrow.KindTurnFailed, turnID, "", fail)
	return r, running, !running && !closed, err
}

func Stop(
	st State,
	diff,
	interrupted,
	reason string,
) (
	[]ledgerrow.Row,
	error,
) {
	rows, err := Stopping(st, reason)
	if err != nil {
		return nil, err
	}
	if t, ok := st.RunningTurn(); ok {
		ended, err := ledgerrow.NewRow(ledgerrow.KindTurnEnded, t.ID, "", turn.Ended{
			Status: string(turn.StatusInterrupted), Reason: reason, RunnerID: t.RunnerID, Diff: diff,
		})
		if err != nil {
			return nil, err
		}
		rows = append(rows, ended)
	}
	settled, err := Settle(st, func(p prompt.Prompt) bool {
		return interrupted == "" || p.Delivery != prompt.DeliveryType || p.RunnerID != interrupted
	}, reason)
	return append(rows, settled...), err
}

func Leave(
	st State,
	runnerID string,
	command func(text string) bool,
) (
	[]ledgerrow.Row,
	error,
) {
	var rows []ledgerrow.Row
	if t, ok := st.RunningTurn(); ok && t.RunnerID == runnerID {
		ended, err := EndTurn(st, turn.StatusInterrupted, marker.SessionChanged)
		if err != nil {
			return nil, err
		}
		rows = ended
	}
	settled, err := SettleUntaken(st, func(p prompt.Prompt) bool { return p.RunnerID == runnerID }, command)
	return append(rows, settled...), err
}

func Exit(
	st State,
	e runner.Exited,
	reason string,
) (
	[]ledgerrow.Row,
	error,
) {
	rows, err := proceedAsksOf(st, e.RunnerID)
	if err != nil {
		return nil, err
	}
	if t, ok := st.RunningTurn(); ok && t.RunnerID == e.RunnerID {
		ended, err := EndTurn(st, turn.StatusInterrupted, reason)
		if err != nil {
			return nil, err
		}
		rows = append(rows, ended...)
	}
	row, err := ledgerrow.NewRow(ledgerrow.KindRunnerExited, "", "", e)
	if err != nil {
		return nil, err
	}
	settled, err := SettleCarried(st, e.RunnerID, reason)
	if err != nil {
		return nil, err
	}
	failed, err := unanswered(st, e)
	if err != nil {
		return nil, err
	}
	return append(append(append(rows, row), settled...), failed...), nil
}

func unanswered(
	st State,
	e runner.Exited,
) (
	rows []ledgerrow.Row,
	err error,
) {
	if e.Reason != agent.ExitExited {
		return nil, nil
	}
	for _, p := range st.PendingPrompts() {
		if p.RunnerID != e.RunnerID || p.TurnID == "" {
			continue
		}
		r, err := ledgerrow.NewRow(ledgerrow.KindTurnFailed, p.TurnID, "", turn.Failed{
			Reason: prompt.ReasonRunnerExited, Detail: unansweredDetail,
		})
		if err != nil {
			return nil, err
		}
		rows = append(rows, r)
	}
	return rows, nil
}

func proceedAsksOf(
	st State,
	runnerID string,
) (
	rows []ledgerrow.Row,
	err error,
) {
	for _, a := range st.PendingAsks() {
		if !st.turns.RanOn(a.TurnID, runnerID) {
			continue
		}
		resolved, err := ResolveAsk(st, a.AskID, ledgerask.ResolutionProceeded, nil)
		if err != nil {
			return nil, err
		}
		rows = append(rows, resolved...)
	}
	return rows, nil
}

func Halt(
	st State,
	diff,
	cause string,
) (
	[]ledgerrow.Row,
	error,
) {
	rows, err := Stop(st, diff, "", cause)
	if err != nil {
		return nil, err
	}
	for _, id := range st.LiveShells() {
		running, _ := st.ShellOf(id)
		r, err := ledgerrow.NewRow(ledgerrow.KindShell, running.TurnID, running.Scope, ledgershell.Body{
			Phase: ledgershell.End, ShellID: id, Status: ledgershell.Stopped, Cause: cause,
		})
		if err != nil {
			return nil, err
		}
		rows = append(rows, r)
	}
	return rows, nil
}

func Stopping(
	st State,
	cause string,
) (
	rows []ledgerrow.Row,
	err error,
) {
	for _, a := range st.Subagents() {
		r, err := ledgerrow.NewRow(ledgerrow.KindSubagent, a.TurnID, a.Scope, ledgersubagent.Body{
			Phase: ledgersubagent.Stop, SpawnToolID: a.SpawnToolID, Status: string(ledgersubagent.Interrupted), Cause: cause,
		})
		if err != nil {
			return nil, err
		}
		rows = append(rows, r)
	}
	return rows, nil
}

func ResolveAsk(
	st State,
	askID,
	resolution string,
	optionIDs []string,
) (
	[]ledgerrow.Row,
	error,
) {
	p, ok := st.asks.Get(askID)
	if !ok {
		return nil, nil
	}
	r, err := ledgerrow.NewRow(ledgerrow.KindAskResolved, p.TurnID, p.Scope, ledgerask.Resolved{
		AskID: askID, Resolution: resolution, OptionIDs: optionIDs,
	})
	return []ledgerrow.Row{r}, err
}

func (s State) CompactionEndedBefore(next ledgerrow.Row) (
	[]ledgerrow.Row,
	error,
) {
	if !s.compaction.OutlivedBy(next) {
		return nil, nil
	}
	return EndCompaction(s)
}

func EndCompaction(st State) (
	[]ledgerrow.Row,
	error,
) {
	if open, _ := st.Compaction(); !open {
		return nil, nil
	}
	r, err := ledgerrow.NewRow(ledgerrow.KindMarker, "", "", marker.Marker{Kind: marker.CompactionEnded, Detail: st.compaction.Detail()})
	return []ledgerrow.Row{r}, err
}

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

func Settle(
	st State,
	match func(prompt.Prompt) bool,
	reason string,
) (
	[]ledgerrow.Row,
	error,
) {
	return settleWith(st, match, prompt.Settled{Reason: reason})
}

func SettleConsumed(
	st State,
	match func(prompt.Prompt) bool,
	reason string,
) (
	[]ledgerrow.Row,
	error,
) {
	return settleWith(st, match, prompt.Settled{Consumed: true, Reason: reason})
}

func settleWith(
	st State,
	match func(prompt.Prompt) bool,
	outcome prompt.Settled,
) (
	rows []ledgerrow.Row,
	err error,
) {
	for _, p := range st.PendingPrompts() {
		if !match(p) {
			continue
		}
		outcome.RequestID = p.RequestID
		var r ledgerrow.Row
		if r, err = ledgerrow.NewRow(ledgerrow.KindPromptSettled, "", "", outcome); err != nil {
			return nil, err
		}
		rows = append(rows, r)
	}
	return rows, nil
}

func SettleCarried(
	st State,
	runnerID string,
	reason string,
) (
	[]ledgerrow.Row,
	error,
) {
	return Settle(st, func(p prompt.Prompt) bool { return p.RunnerID == runnerID }, reason)
}

func SettleUntaken(
	st State,
	match func(prompt.Prompt) bool,
	command func(text string) bool,
) (
	[]ledgerrow.Row,
	error,
) {
	isCommand := func(p prompt.Prompt) bool { return command != nil && command(cmp.Or(p.Dispatch, p.Text)) }
	ran, err := SettleConsumed(st, func(p prompt.Prompt) bool { return match(p) && isCommand(p) }, prompt.ReasonProviderBuiltin)
	if err != nil {
		return nil, err
	}
	rest, err := Settle(st, func(p prompt.Prompt) bool { return match(p) && !isCommand(p) }, prompt.ReasonNotAcknowledged)
	return append(ran, rest...), err
}

func SettleOvertaken(
	st State,
	runnerID string,
	command func(text string) bool,
) (
	[]ledgerrow.Row,
	error,
) {
	return SettleUntaken(st, func(p prompt.Prompt) bool {
		return p.RunnerID == runnerID && p.Delivery == prompt.DeliveryType
	}, command)
}

func SettleOrphaned(
	st State,
	live func(runnerID string) bool,
) (
	[]ledgerrow.Row,
	error,
) {
	return Settle(st, func(p prompt.Prompt) bool { return p.RunnerID != "" && !live(p.RunnerID) }, prompt.ReasonRunnerExited)
}
