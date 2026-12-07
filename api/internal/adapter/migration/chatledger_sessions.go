package migration

import (
	"cmp"
	"maps"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func (c *chatledgerConversion) bindSessions(
	in ChatledgerLegacyChat,
	owner ChatledgerOwner,
) {
	c.current, c.bound = map[string]string{}, map[string]bool{}
	byProvider := map[string][]ChatledgerLegacyConversation{}
	for _, conv := range in.Conversations {
		if conv.ProviderID == "" || conv.SessionID == "" {
			c.skipf("agent_chat_conversations %q of %q: names no provider or no session", conv.SessionID, conv.ProviderID)
			continue
		}
		byProvider[conv.ProviderID] = append(byProvider[conv.ProviderID], conv)
	}
	for _, provider := range slices.Sorted(maps.Keys(byProvider)) {
		c.bindProvider(provider, byProvider[provider], in.Turns, owner)
	}
}

func (c *chatledgerConversion) bindProvider(
	provider string,
	convs []ChatledgerLegacyConversation,
	turns []ChatledgerLegacyTurn,
	owner ChatledgerOwner,
) {
	current := currentSession(convs, turns)
	bindAt := map[string]time.Time{}
	for _, conv := range convs {
		bindAt[conv.SessionID] = earliest(conv.FirstSeenAt, conv.LastActiveAt, firstTurnOn(turns, provider, conv.SessionID, current))
	}
	slices.SortFunc(convs, func(
		a ChatledgerLegacyConversation,
		b ChatledgerLegacyConversation,
	) int {
		return cmp.Or(bindAt[a.SessionID].Compare(bindAt[b.SessionID]), cmp.Compare(a.SessionID, b.SessionID))
	})
	for _, conv := range convs {
		if conv.SessionID == current {
			c.bindCurrent(provider, conv.SessionID, bindAt[conv.SessionID], owner)
			continue
		}
		c.bind(provider, conv.SessionID, bindAt[conv.SessionID], owner)
	}
	if last := convs[len(convs)-1]; last.SessionID != current && c.current[provider] == current {
		c.bindCurrent(provider, current, bindAt[last.SessionID], owner)
	}
}

func (c *chatledgerConversion) bindCurrent(
	provider string,
	sessionID string,
	at time.Time,
	owner ChatledgerOwner,
) {
	if c.bind(provider, sessionID, at, owner) {
		c.current[provider] = sessionID
	}
}

func (c *chatledgerConversion) bind(
	provider string,
	sessionID string,
	at time.Time,
	owner ChatledgerOwner,
) (bound bool) {
	if other, ok := owner(provider, sessionID); ok && other != c.chatID {
		c.emit(ruleSession, at, 0, ledger.KindMarker, "", "", ledger.Marker{Kind: ledger.MarkerSessionConflict, Detail: sessionID})
		return false
	}
	c.emit(ruleSession, at, 0, ledger.KindSessionBound, "", "",
		ledger.SessionBound{Provider: provider, SessionID: sessionID, Cause: ledger.CauseAnnounced})
	c.bound[provider+"\x00"+sessionID] = true
	return true
}

func currentSession(
	convs []ChatledgerLegacyConversation,
	turns []ChatledgerLegacyTurn,
) string {
	known := map[string]bool{}
	for _, conv := range convs {
		known[conv.SessionID] = true
	}
	var newest *ChatledgerLegacyTurn
	for i, t := range turns {
		if t.ProviderID != convs[0].ProviderID || !known[t.SessionID] {
			continue
		}
		if newest == nil || t.StartedAt.After(newest.StartedAt) {
			newest = &turns[i]
		}
	}
	if newest != nil {
		return newest.SessionID
	}
	last := slices.MaxFunc(convs, func(
		a ChatledgerLegacyConversation,
		b ChatledgerLegacyConversation,
	) int {
		return cmp.Or(a.LastActiveAt.Compare(b.LastActiveAt), cmp.Compare(a.SessionID, b.SessionID))
	})
	return last.SessionID
}

func firstTurnOn(
	turns []ChatledgerLegacyTurn,
	provider string,
	sessionID string,
	current string,
) (out time.Time) {
	for _, t := range turns {
		on := t.SessionID == sessionID || t.SessionID == "" && sessionID == current
		if t.ProviderID == provider && on {
			out = earliest(out, t.StartedAt)
		}
	}
	return out
}

func (c *chatledgerConversion) sessionOf(
	provider string,
	sessionID string,
) string {
	if sessionID == "" {
		return c.current[provider]
	}
	if c.bound[provider+"\x00"+sessionID] {
		return sessionID
	}
	return ""
}
