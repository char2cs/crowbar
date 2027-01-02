package ledger

import (
	"fmt"

	ledgerask "github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/plan"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/queue"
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
	if apply, ok := appliers()[r.Kind]; ok {
		apply(s, r)
	}
	s.agents.Apply(r)
}

func appliers() map[ledgerrow.Kind]func(*State, ledgerrow.Row) {
	return map[ledgerrow.Kind]func(*State, ledgerrow.Row){
		ledgerrow.KindUserMessage:   (*State).receivePrompt,
		ledgerrow.KindTurnStarted:   (*State).startTurn,
		ledgerrow.KindTurnEnded:     (*State).endTurn,
		ledgerrow.KindTurnFailed:    (*State).failTurn,
		ledgerrow.KindPromptSettled: (*State).settlePrompt,
		ledgerrow.KindSessionBound:  (*State).bindConversation,
		ledgerrow.KindSessionLost:   (*State).loseConversation,
		ledgerrow.KindMarker:        (*State).applyMarker,
		ledgerrow.KindRunnerStarted: (*State).startRunner,
		ledgerrow.KindRunnerExited:  (*State).exitRunner,
		ledgerrow.KindAssistantText: (*State).applyMessage,
		ledgerrow.KindToolCall:      (*State).applyTool,
		ledgerrow.KindAsk:           (*State).openAsk,
		ledgerrow.KindAskResolved:   (*State).resolveAsk,
		ledgerrow.KindSubagent:      (*State).stopScope,
		ledgerrow.KindPlan:          (*State).applyPlan,
		ledgerrow.KindMove:          (*State).applyMove,
		ledgerrow.KindShell:         (*State).applyShell,
		ledgerrow.KindPromptQueued:  (*State).queuePrompt,
		ledgerrow.KindQueue:         (*State).holdQueue,
	}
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
	running, _ := s.turns.Running()
	if !s.turns.End(r) {
		return
	}
	s.interruptPrompt(running, r)
	outlives := s.agents.Running()
	s.asks.Abandon(func(a ledgerask.Pending) bool {
		return a.TurnID == r.TurnID && (!outlives || !a.Answerable)
	})
	if provider, sessionID, closes := s.turns.Session(); closes {
		s.conversations.MarkTurned(provider, sessionID)
	}
}

func (s *State) interruptPrompt(
	running turn.Turn,
	r ledgerrow.Row,
) {
	body, err := ledgerrow.DecodeBody[turn.Ended](r)
	takenBack := err == nil && body.Reason == prompt.ReasonRetracted
	if takenBack && running.ID == r.TurnID {
		s.prompts.Interrupt(running.RequestID, body.TakeBack)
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

func (s *State) receivePrompt(r ledgerrow.Row) {
	s.prompts.Receive(r)
	if body, err := ledgerrow.DecodeBody[prompt.UserMessage](r); err == nil {
		s.queue.Close(body.RequestID)
		s.queue.Retry(body.RetryOf)
	}
}

func (s *State) settlePrompt(r ledgerrow.Row) {
	s.prompts.Settle(r)
	body, err := ledgerrow.DecodeBody[prompt.Settled](r)
	if err != nil {
		return
	}
	receipt, sent := s.Receipt(body.RequestID)
	if !sent && body.Reason == prompt.ReasonRetracted {
		s.queue.Withdraw(body.RequestID, body.TakeBack)
	}
	if sent && receipt.Failed() {
		s.queue.Fail(body.RequestID, receipt.Reason)
	}
}

func (s *State) queuePrompt(r ledgerrow.Row) { s.queue.Add(r) }

func (s *State) holdQueue(r ledgerrow.Row) { s.queue.Hold(r) }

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
	case ledgerrow.KindPromptQueued, ledgerrow.KindQueue:
		return queue.Check, true
	}
	return nil, false
}
