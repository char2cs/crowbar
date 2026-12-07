package transcript

import (
	"slices"
	"time"
)

const (
	CauseAssigned  = "assigned"
	CauseAnnounced = "announced"
	CauseFresh     = "fresh"
	CauseMoved     = "moved"
	CauseCleared   = "cleared"
)

const ReasonMovedAway = "resumed in another chat"

const (
	ConversationUnbound ConversationState = "unbound"
	ConversationBound   ConversationState = "bound"
	ConversationLost    ConversationState = "lost"
)

func (s ConversationState) successors() []ConversationState {
	switch s {
	case ConversationUnbound, ConversationLost:
		return []ConversationState{ConversationBound}
	case ConversationBound:
		return []ConversationState{ConversationLost, ConversationBound}
	}
	return nil
}

func (s State) Conversation(provider string) (
	Conversation,
	bool,
) {
	i, ok := s.current[provider]
	if !ok {
		return Conversation{}, false
	}
	return cloneConversation(s.conversations[i]), true
}

func cloneConversation(c Conversation) Conversation {
	c.MCPServers = slices.Clone(c.MCPServers)
	return c
}

func (s State) RelayConversation(relayID string) (
	Conversation,
	bool,
) {
	if relayID == "" {
		return Conversation{}, false
	}
	for _, i := range s.current {
		if c := s.conversations[i]; c.State == ConversationBound && c.RelayID == relayID {
			return cloneConversation(c), true
		}
	}
	return Conversation{}, false
}

func (s State) ClearedAt() time.Time { return s.clearedAt }

func (s State) Conversations() []Conversation {
	out := slices.Clone(s.conversations)
	for i := range out {
		out[i] = cloneConversation(out[i])
	}
	return out
}

func (s *State) applySessionBound(r Row) {
	body, err := DecodeBody[SessionBound](r)
	if err != nil {
		return
	}
	if i, ok := s.current[body.Provider]; ok && s.conversations[i].State == ConversationBound {
		s.conversations[i].State = ConversationUnbound
	}
	i := slices.IndexFunc(s.conversations, func(c Conversation) bool {
		return c.Provider == body.Provider && c.SessionID == body.SessionID
	})
	if i < 0 {
		s.conversations = append(s.conversations, Conversation{Provider: body.Provider, SessionID: body.SessionID})
		i = len(s.conversations) - 1
	}
	s.conversations[i].State, s.conversations[i].BoundAt, s.conversations[i].Cause = ConversationBound, r.At, body.Cause
	s.conversations[i].RelayID = body.RelayID
	s.conversations[i].MCPServers = slices.Clone(body.MCPServers)
	if body.Cause == CauseCleared {
		s.clearedAt = r.At
	}
	if s.current == nil {
		s.current = map[string]int{}
	}
	s.current[body.Provider] = i
}

func (s *State) markTurned(
	provider,
	sessionID string,
) {
	i := slices.IndexFunc(s.conversations, func(c Conversation) bool {
		return c.Provider == provider && c.SessionID == sessionID
	})
	if sessionID != "" && i >= 0 {
		s.conversations[i].Turned = true
	}
}

func (s *State) applySessionLost(r Row) {
	body, err := DecodeBody[SessionLost](r)
	if err != nil {
		return
	}
	i, ok := s.current[body.Provider]
	if !ok || s.conversations[i].SessionID != body.SessionID {
		return
	}
	s.conversations[i].State, _ = s.conversations[i].State.Next(ConversationLost)
}

func Assign(
	st State,
	provider,
	sessionID string,
) (
	Row,
	error,
) {
	body := SessionBound{Provider: provider, SessionID: sessionID, Cause: CauseAssigned}
	if c, ok := st.Conversation(provider); ok {
		body.Previous = c.SessionID
		untouchedFresh := c.Cause == CauseFresh && !c.Turned
		if c.State == ConversationLost || untouchedFresh {
			body.Cause = CauseFresh
		}
	}
	return NewRow(KindSessionBound, "", "", body)
}

func Announce(
	st State,
	provider,
	sessionID,
	owner,
	relayID string,
	servers []string,
) (
	[]Row,
	error,
) {
	return announce(st, provider, sessionID, owner, relayID, servers, CauseAnnounced)
}

func AnnounceCleared(
	st State,
	provider,
	sessionID string,
) (
	[]Row,
	error,
) {
	return announce(st, provider, sessionID, "", "", nil, CauseCleared)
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
	[]Row,
	error,
) {
	c, ok := st.Conversation(provider)
	if ok && c.bindsSession(sessionID) {
		return nil, nil
	}
	holds := ok && c.Resumable()
	if owner != "" && holds {
		r, err := NewRow(KindMarker, "", "", Marker{Kind: MarkerSessionConflict, Detail: sessionID, Owner: owner})
		return []Row{r}, err
	}
	bound := SessionBound{Provider: provider, SessionID: sessionID, Cause: cause, RelayID: relayID, MCPServers: servers}
	if owner != "" {
		bound.Cause, bound.From = CauseMoved, owner
	}
	if ok && c.SessionID != sessionID {
		bound.Previous = c.SessionID
	}
	r, err := NewRow(KindSessionBound, "", "", bound)
	if err != nil || !holds {
		return []Row{r}, err
	}
	m, err := NewRow(KindMarker, "", "", Marker{Kind: MarkerSessionChanged, Detail: sessionID})
	return []Row{r, m}, err
}

func Lose(
	st State,
	provider,
	sessionID,
	reason,
	runnerID string,
) (
	[]Row,
	error,
) {
	return lose(st, SessionLost{Provider: provider, SessionID: sessionID, Reason: reason}, runnerID)
}

func MoveAway(
	st State,
	provider,
	sessionID,
	toChat,
	runnerID string,
) (
	[]Row,
	error,
) {
	return lose(st, SessionLost{Provider: provider, SessionID: sessionID, Reason: ReasonMovedAway, MovedTo: toChat}, runnerID)
}

func lose(
	st State,
	body SessionLost,
	runnerID string,
) (
	[]Row,
	error,
) {
	if c, ok := st.Conversation(body.Provider); !ok || !c.bindsSession(body.SessionID) {
		return nil, nil
	}
	lost, err := NewRow(KindSessionLost, "", "", body)
	if err != nil {
		return nil, err
	}
	settled, err := SettleCarried(st, runnerID, ReasonSessionLost)
	return append([]Row{lost}, settled...), err
}

func (c Conversation) bindsSession(sessionID string) bool {
	return c.SessionID == sessionID && c.State == ConversationBound
}

func (c Conversation) Resumable() bool {
	return c.State == ConversationBound && c.Turned
}

func (s ConversationState) Next(to ConversationState) (
	ConversationState,
	bool,
) {
	if slices.Contains(s.successors(), to) {
		return to, true
	}
	return s, false
}
