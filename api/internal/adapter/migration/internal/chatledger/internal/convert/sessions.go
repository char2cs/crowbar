package convert

import (
	"cmp"
	"maps"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacychat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/output"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/turn"
	ledgermarker "github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/session"
)

func (c *chatledgerConversion) bindSessions(
	in legacychat.Chat,
	owner output.Owner,
) {
	c.current, c.bound = map[string]string{}, map[string]bool{}
	byProvider := map[string][]dialogue.Conversation{}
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
	convs []dialogue.Conversation,
	turns []turn.Turn,
	owner output.Owner,
) {
	current := currentSession(convs, turns)
	bindAt := map[string]time.Time{}
	for _, conv := range convs {
		bindAt[conv.SessionID] = legacychat.Earliest(conv.FirstSeenAt, conv.LastActiveAt, firstTurnOn(turns, provider, conv.SessionID, current))
	}
	slices.SortFunc(convs, func(
		a dialogue.Conversation,
		b dialogue.Conversation,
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
	owner output.Owner,
) {
	if c.bind(provider, sessionID, at, owner) {
		c.current[provider] = sessionID
	}
}

func (c *chatledgerConversion) bind(
	provider string,
	sessionID string,
	at time.Time,
	owner output.Owner,
) (bound bool) {
	if other, ok := owner(provider, sessionID); ok && other != c.chatID {
		c.emit(ruleSession, at, 0, ledgerrow.KindMarker, "", "", ledgermarker.Marker{Kind: ledgermarker.SessionConflict, Detail: sessionID})
		return false
	}
	c.emit(ruleSession, at, 0, ledgerrow.KindSessionBound, "", "",
		session.Bound{Provider: provider, SessionID: sessionID, Cause: session.CauseAnnounced})
	c.bound[provider+"\x00"+sessionID] = true
	return true
}

func currentSession(
	convs []dialogue.Conversation,
	turns []turn.Turn,
) string {
	known := map[string]bool{}
	for _, conv := range convs {
		known[conv.SessionID] = true
	}
	var newest *turn.Turn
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
		a dialogue.Conversation,
		b dialogue.Conversation,
	) int {
		return cmp.Or(a.LastActiveAt.Compare(b.LastActiveAt), cmp.Compare(a.SessionID, b.SessionID))
	})
	return last.SessionID
}

func firstTurnOn(
	turns []turn.Turn,
	provider string,
	sessionID string,
	current string,
) (out time.Time) {
	for _, t := range turns {
		on := t.SessionID == sessionID || t.SessionID == "" && sessionID == current
		if t.ProviderID == provider && on {
			out = legacychat.Earliest(out, t.StartedAt)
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
