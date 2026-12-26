package conversation

import (
	"maps"
	"slices"
	"time"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/session"
)

type Book struct {
	conversations []Conversation
	current       map[string]int
	clearedAt     time.Time
}

func (b Book) Clone() Book {
	b.conversations = slices.Clone(b.conversations)
	b.current = maps.Clone(b.current)
	return b
}

func cloneConversation(c Conversation) Conversation {
	c.MCPServers = slices.Clone(c.MCPServers)
	return c
}

func (b Book) Of(provider string) (
	Conversation,
	bool,
) {
	i, ok := b.current[provider]
	if !ok {
		return Conversation{}, false
	}
	return cloneConversation(b.conversations[i]), true
}

func (b Book) ClearedAt() time.Time { return b.clearedAt }

func (b Book) All() []Conversation {
	out := slices.Clone(b.conversations)
	for i := range out {
		out[i] = cloneConversation(out[i])
	}
	return out
}

func (b *Book) Bind(r ledgerrow.Row) {
	body, err := ledgerrow.DecodeBody[session.Bound](r)
	if err != nil {
		return
	}
	if i, ok := b.current[body.Provider]; ok && b.conversations[i].State == Bound {
		b.conversations[i].State = Unbound
	}
	i := slices.IndexFunc(b.conversations, func(c Conversation) bool {
		return c.Provider == body.Provider && c.SessionID == body.SessionID
	})
	if i < 0 {
		b.conversations = append(b.conversations, Conversation{Provider: body.Provider, SessionID: body.SessionID})
		i = len(b.conversations) - 1
	}
	b.conversations[i].State, b.conversations[i].BoundAt, b.conversations[i].Cause = Bound, r.At, body.Cause
	b.conversations[i].RelayID = body.RelayID
	b.conversations[i].MCPServers = slices.Clone(body.MCPServers)
	if body.Cause == session.CauseCleared {
		b.clearedAt = r.At
	}
	if b.current == nil {
		b.current = map[string]int{}
	}
	b.current[body.Provider] = i
}

func (b *Book) Lose(r ledgerrow.Row) {
	body, err := ledgerrow.DecodeBody[session.Lost](r)
	if err != nil {
		return
	}
	i, ok := b.current[body.Provider]
	if !ok || b.conversations[i].SessionID != body.SessionID {
		return
	}
	b.conversations[i].State, _ = b.conversations[i].State.Next(Lost)
}

func (b *Book) MarkTurned(
	provider,
	sessionID string,
) {
	i := slices.IndexFunc(b.conversations, func(c Conversation) bool {
		return c.Provider == provider && c.SessionID == sessionID
	})
	if sessionID != "" && i >= 0 {
		b.conversations[i].Turned = true
	}
}
