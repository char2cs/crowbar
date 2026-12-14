package ledger

import (
	"maps"
	"slices"
	"strings"
)

const keepTurns = 2

func (s State) ProviderTurn(providerTurnID string) (
	string,
	bool,
) {
	id, ok := s.keys.provider[providerTurnID]
	return id, ok && providerTurnID != ""
}

func (s State) RunnerTurn(runnerID string) (
	string,
	bool,
) {
	for i := len(s.keys.turns) - 1; i >= 0; i-- {
		if t := s.keys.turns[i]; t.runnerID == runnerID && runnerID != "" {
			return t.id, true
		}
	}
	return "", false
}

func ref(
	scope,
	id string,
) string {
	return scope + "\x00" + id
}

func unref(key string) (
	scope,
	id string,
) {
	scope, id, _ = strings.Cut(key, "\x00")
	return scope, id
}

func Fold(
	chatID string,
	rows []Row,
) (s State) {
	s = State{ChatID: chatID}
	for _, r := range rows {
		s.Apply(r)
	}
	return s
}

func applier(kind Kind) (
	func(*State, Row),
	bool,
) {
	if apply, ok := lifecycleApplier(kind); ok {
		return apply, true
	}
	return contentApplier(kind)
}

func lifecycleApplier(kind Kind) (
	func(*State, Row),
	bool,
) {
	switch string(kind) {
	case string(KindUserMessage):
		return (*State).applyUserMessage, true
	case string(KindTurnStarted):
		return (*State).startTurn, true
	case string(KindTurnEnded):
		return (*State).applyTurnEnded, true
	case string(KindTurnFailed):
		return (*State).applyTurnFailed, true
	case string(KindPromptSettled):
		return (*State).applyPromptSettled, true
	case string(KindSessionBound):
		return (*State).applySessionBound, true
	case string(KindSessionLost):
		return (*State).applySessionLost, true
	case string(KindMarker):
		return (*State).applyMarker, true
	case string(KindRunnerStarted):
		return (*State).applyRunnerStarted, true
	case string(KindRunnerExited):
		return (*State).applyRunnerExited, true
	}
	return nil, false
}

func contentApplier(kind Kind) (
	func(*State, Row),
	bool,
) {
	switch string(kind) {
	case string(KindAssistantText):
		return (*State).applyAssistantText, true
	case string(KindToolCall):
		return (*State).applyToolCall, true
	case string(KindAsk):
		return (*State).applyAsk, true
	case string(KindAskResolved):
		return (*State).applyAskResolved, true
	case string(KindSubagent):
		return (*State).applySubagent, true
	case string(KindPlan):
		return (*State).applyPlan, true
	case string(KindMove):
		return (*State).applyMove, true
	case string(KindShell):
		return (*State).applyShell, true
	}
	return nil, false
}

func (s *State) Apply(r Row) {
	if r.Seq > s.head {
		s.head = r.Seq
	}
	if apply, ok := applier(r.Kind); ok {
		apply(s, r)
	}
	s.agents.Apply(r)
}

func (s *State) startTurn(r Row) {
	if body, err := DecodeBody[TurnStarted](r); err == nil && s.startsTurn(r) {
		s.advance(body.RequestID, func(p *Prompt) { p.Status = PromptStatusDelivered })
		s.noteDelivered(body.RequestID)
		s.applyTurnStarted(r, body)
	}
}

func (s *State) applyPromptSettled(r Row) {
	if body, err := DecodeBody[PromptSettled](r); err == nil {
		s.advance(body.RequestID, func(p *Prompt) {
			p.Status, p.Consumed, p.Reason = PromptStatusSettled, body.Consumed, body.Reason
		})
	}
}

func (s *State) applyUserMessage(r Row) {
	body, err := DecodeBody[UserMessage](r)
	fromCrowbar := body.Origin == OriginCrowbar && body.RequestID != ""
	if err != nil || !fromCrowbar {
		return
	}
	if _, seen := s.receipts[body.RequestID]; seen {
		return
	}
	if s.receipts == nil {
		s.receipts = map[string]Prompt{}
	}
	s.receipts[body.RequestID] = Prompt{
		RequestID: body.RequestID, TurnID: r.TurnID, Text: body.Text, Dispatch: body.Dispatch,
		Delivery: body.Delivery, RunnerID: body.RunnerID, Status: PromptStatusPending, At: r.At,
	}
	s.pending = append(s.pending, body.RequestID)
}

func (s *State) advance(
	requestID string,
	move func(*Prompt),
) {
	p, ok := s.receipts[requestID]
	if !ok || p.Status != PromptStatusPending {
		return
	}
	move(&p)
	s.receipts[requestID] = p
	s.pending = slices.DeleteFunc(s.pending, func(id string) bool { return id == requestID })
}

func (s State) Clone() State {
	s.receipts = maps.Clone(s.receipts)
	s.pending = slices.Clone(s.pending)
	s.conversations = slices.Clone(s.conversations)
	s.current = maps.Clone(s.current)
	s.launches = maps.Clone(s.launches)
	s.keys = s.keys.clone()
	s.agents = s.agents.clone()
	s.plan = slices.Clone(s.plan)
	s.moves = s.moves.clone()
	s.shells = maps.Clone(s.shells)
	return s
}

func (s State) Head() int64 { return s.head }

func (s State) HasOpenWork() bool {
	_, running := s.RunningTurn()
	return len(s.pending) > 0 || running || s.hasLive || len(s.Subagents()) > 0 || s.moves.pending != nil
}

func (s State) PendingPrompts() (out []Prompt) {
	out = make([]Prompt, 0, len(s.pending))
	for _, id := range s.pending {
		out = append(out, s.receipts[id])
	}
	return out
}

func (s State) Receipt(requestID string) (
	Prompt,
	bool,
) {
	p, ok := s.receipts[requestID]
	return p, ok
}

func (k *keys) init() *keys {
	if k.provider == nil {
		k.provider, k.messages, k.lastMain = map[string]string{}, map[string]messageKeys{}, map[string]string{}
		k.tools, k.asks = map[string]toolKeys{}, map[string]PendingAsk{}
	}
	return k
}

func (k keys) clone() keys {
	k.turns = slices.Clone(k.turns)
	k.provider, k.messages, k.lastMain = maps.Clone(k.provider), maps.Clone(k.messages), maps.Clone(k.lastMain)
	k.tools, k.asks = maps.Clone(k.tools), maps.Clone(k.asks)
	return k
}

func (k *keys) openTurn(
	turnID,
	providerTurnID,
	runnerID string,
) string {
	k.init()
	if providerTurnID != "" {
		k.provider[providerTurnID] = turnID
	}
	k.turns = append(slices.Clip(k.turns), keptTurn{id: turnID, runnerID: runnerID})
	if len(k.turns) <= keepTurns {
		return ""
	}
	gone := k.turns[0].id
	k.turns = k.turns[1:]
	maps.DeleteFunc(k.provider, func(
		_,
		t string,
	) bool {
		return t == gone
	})
	maps.DeleteFunc(k.messages, func(
		_ string,
		m messageKeys,
	) bool {
		return m.turnID == gone
	})
	maps.DeleteFunc(k.tools, func(
		_ string,
		t toolKeys,
	) bool {
		return t.turnID == gone
	})
	maps.DeleteFunc(k.asks, func(
		_ string,
		a PendingAsk,
	) bool {
		return a.TurnID == gone
	})
	delete(k.lastMain, gone)
	return gone
}

func (k keys) ranOn(
	turnID,
	runnerID string,
) bool {
	ran := k.runnerOf(turnID)
	return ran == "" || ran == runnerID
}

func (k keys) runnerOf(turnID string) string {
	for _, t := range k.turns {
		if t.id == turnID {
			return t.runnerID
		}
	}
	return ""
}
