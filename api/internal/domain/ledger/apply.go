package ledger

import (
	"fmt"

	ledgerask "github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/plan"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/session"
	ledgershell "github.com/char2cs/crowbar/api/internal/domain/ledger/shell"
	ledgersubagent "github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func (s *State) Apply(r ledgerrow.Row) {
	if r.Seq > s.head {
		s.head = r.Seq
	}
	if apply, ok := applier(r.Kind); ok {
		apply(s, r)
	}
	s.agents.Apply(r)
}

func applier(kind ledgerrow.Kind) (
	func(*State, ledgerrow.Row),
	bool,
) {
	if apply, ok := lifecycleApplier(kind); ok {
		return apply, true
	}
	return contentApplier(kind)
}

func lifecycleApplier(kind ledgerrow.Kind) (
	func(*State, ledgerrow.Row),
	bool,
) {
	switch string(kind) {
	case string(ledgerrow.KindUserMessage):
		return (*State).receivePrompt, true
	case string(ledgerrow.KindTurnStarted):
		return (*State).startTurn, true
	case string(ledgerrow.KindTurnEnded):
		return (*State).endTurn, true
	case string(ledgerrow.KindTurnFailed):
		return (*State).failTurn, true
	case string(ledgerrow.KindPromptSettled):
		return (*State).settlePrompt, true
	case string(ledgerrow.KindSessionBound):
		return (*State).bindConversation, true
	case string(ledgerrow.KindSessionLost):
		return (*State).loseConversation, true
	case string(ledgerrow.KindMarker):
		return (*State).applyMarker, true
	case string(ledgerrow.KindRunnerStarted):
		return (*State).startRunner, true
	case string(ledgerrow.KindRunnerExited):
		return (*State).exitRunner, true
	}
	return nil, false
}

func contentApplier(kind ledgerrow.Kind) (
	func(*State, ledgerrow.Row),
	bool,
) {
	switch string(kind) {
	case string(ledgerrow.KindAssistantText):
		return (*State).applyMessage, true
	case string(ledgerrow.KindToolCall):
		return (*State).applyTool, true
	case string(ledgerrow.KindAsk):
		return (*State).openAsk, true
	case string(ledgerrow.KindAskResolved):
		return (*State).resolveAsk, true
	case string(ledgerrow.KindSubagent):
		return (*State).stopScope, true
	case string(ledgerrow.KindPlan):
		return (*State).applyPlan, true
	case string(ledgerrow.KindMove):
		return (*State).applyMove, true
	case string(ledgerrow.KindShell):
		return (*State).applyShell, true
	}
	return nil, false
}

func (s *State) startTurn(r ledgerrow.Row) {
	body, err := ledgerrow.DecodeBody[turn.Started](r)
	if err != nil || !s.turns.Starts(r) {
		return
	}
	s.prompts.Deliver(body.RequestID)
	s.moves.NoteDelivered(body.RequestID)
	if body.Persists != turn.PersistsEnd {
		s.conversations.MarkTurned(body.Provider, body.SessionID)
	}
	if r.Scope != "" {
		return
	}
	if gone := s.turns.Start(r, body); gone != "" {
		s.forget(gone)
	}
}

func (s *State) forget(turnID string) {
	s.messages.Forget(turnID)
	s.tools.Forget(turnID)
	s.asks.Abandon(func(a ledgerask.Pending) bool { return a.TurnID == turnID })
	s.agents.Forget(turnID)
}

func (s *State) endTurn(r ledgerrow.Row) {
	if !s.turns.End(r) {
		return
	}
	outlives := s.agents.Running()
	s.asks.Abandon(func(a ledgerask.Pending) bool {
		return a.TurnID == r.TurnID && !(outlives && a.Answerable)
	})
	if provider, sessionID, closes := s.turns.Session(); closes {
		s.conversations.MarkTurned(provider, sessionID)
	}
}

func (s *State) failTurn(r ledgerrow.Row) {
	if s.turns.Fail(r) {
		s.asks.Abandon(func(a ledgerask.Pending) bool { return a.TurnID == r.TurnID })
	}
}

func (s *State) applyMarker(r ledgerrow.Row) {
	live, _ := s.runners.Live()
	s.compaction.Apply(r, live.RunnerID)
}

func (s *State) exitRunner(r ledgerrow.Row) {
	runnerID, ok := s.runners.Exit(r)
	if !ok {
		return
	}
	s.asks.Abandon(func(a ledgerask.Pending) bool { return s.turns.RanOn(a.TurnID, runnerID) })
	s.shells.Stop(func(sh ledgershell.Shell) bool { return s.turns.RanOn(sh.TurnID, runnerID) })
}

func (s *State) stopScope(r ledgerrow.Row) {
	body, err := ledgerrow.DecodeBody[ledgersubagent.Body](r)
	stops := err == nil && body.Phase == ledgersubagent.Stop
	if stops && r.Scope != "" {
		s.asks.Abandon(func(a ledgerask.Pending) bool { return a.Scope == r.Scope })
	}
}

func (s *State) receivePrompt(r ledgerrow.Row) { s.prompts.Receive(r) }

func (s *State) settlePrompt(r ledgerrow.Row) { s.prompts.Settle(r) }

func (s *State) bindConversation(r ledgerrow.Row) { s.conversations.Bind(r) }

func (s *State) loseConversation(r ledgerrow.Row) { s.conversations.Lose(r) }

func (s *State) startRunner(r ledgerrow.Row) { s.runners.Start(r) }

func (s *State) applyMessage(r ledgerrow.Row) { s.messages.Apply(r) }

func (s *State) applyTool(r ledgerrow.Row) { s.tools.Apply(r) }

func (s *State) openAsk(r ledgerrow.Row) { s.asks.Open(r) }

func (s *State) resolveAsk(r ledgerrow.Row) { s.asks.Resolve(r) }

func (s *State) applyPlan(r ledgerrow.Row) { s.plan.Apply(r) }

func (s *State) applyMove(r ledgerrow.Row) { s.moves.Apply(r) }

func (s *State) applyShell(r ledgerrow.Row) { s.shells.Apply(r) }

func Check(r ledgerrow.Row) error {
	check, ok := checker(r.Kind)
	if !ok {
		return fmt.Errorf("%w: unknown kind %q", ledgerrow.ErrMalformed, r.Kind)
	}
	return check(r)
}

func checker(kind ledgerrow.Kind) (
	func(ledgerrow.Row) error,
	bool,
) {
	if check, ok := lifecycleChecker(kind); ok {
		return check, true
	}
	return contentChecker(kind)
}

func lifecycleChecker(kind ledgerrow.Kind) (
	func(ledgerrow.Row) error,
	bool,
) {
	switch kind {
	case ledgerrow.KindUserMessage, ledgerrow.KindPromptSettled:
		return prompt.Check, true
	case ledgerrow.KindTurnStarted, ledgerrow.KindTurnEnded, ledgerrow.KindTurnFailed:
		return turn.Check, true
	case ledgerrow.KindSessionBound, ledgerrow.KindSessionLost:
		return session.Check, true
	case ledgerrow.KindRunnerStarted, ledgerrow.KindRunnerExited:
		return runner.Check, true
	case ledgerrow.KindMarker:
		return marker.Check, true
	}
	return nil, false
}

func contentChecker(kind ledgerrow.Kind) (
	func(ledgerrow.Row) error,
	bool,
) {
	switch kind {
	case ledgerrow.KindAssistantText, ledgerrow.KindReasoning:
		return ledgermessage.Check, true
	case ledgerrow.KindToolCall:
		return tool.Check, true
	case ledgerrow.KindAsk, ledgerrow.KindAskResolved:
		return ledgerask.Check, true
	case ledgerrow.KindSubagent:
		return ledgersubagent.Check, true
	case ledgerrow.KindPlan:
		return plan.Check, true
	case ledgerrow.KindMove:
		return move.Check, true
	case ledgerrow.KindShell:
		return ledgershell.Check, true
	}
	return nil, false
}
