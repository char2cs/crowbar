package fold

import (
	"maps"
	"slices"
	"strings"

	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Index struct {
	messages map[string]entry
	lastMain map[string]string
}

func (i Index) Clone() Index {
	i.messages, i.lastMain = maps.Clone(i.messages), maps.Clone(i.lastMain)
	return i
}

func (i *Index) Apply(r ledgerrow.Row) {
	body, err := ledgerrow.DecodeBody[ledgermessage.AssistantText](r)
	if err != nil || body.MessageID == "" {
		return
	}
	if i.messages == nil {
		i.messages, i.lastMain = map[string]entry{}, map[string]string{}
	}
	key := ledgerrow.ScopedKey(r.Scope, body.MessageID)
	m, seen := i.messages[key]
	if !seen {
		m.turnID = r.TurnID
		if r.Scope == "" {
			i.lastMain[r.TurnID] = body.MessageID
		}
	}
	if !slices.Contains(m.indexes, body.Index) {
		m.indexes = append(slices.Clip(m.indexes), body.Index)
	}
	if body.Index == ledgermessage.IndexComplete {
		m.whole = fuller(m.whole, body.Text)
	}
	i.messages[key] = m
}

func (i *Index) Forget(turnID string) {
	maps.DeleteFunc(i.messages, func(
		_ string,
		m entry,
	) bool {
		return m.turnID == turnID
	})
	delete(i.lastMain, turnID)
}

func (i Index) Turn(
	scope,
	messageID string,
) (
	string,
	bool,
) {
	m, ok := i.messages[ledgerrow.ScopedKey(scope, messageID)]
	return m.turnID, ok
}

func (i Index) HasChunk(
	scope,
	messageID string,
	index int,
) bool {
	return slices.Contains(i.messages[ledgerrow.ScopedKey(scope, messageID)].indexes, index)
}

func (i Index) Last(turnID string) (
	string,
	bool,
) {
	id, ok := i.lastMain[turnID]
	return id, ok
}

func (i Index) Whole(
	scope,
	messageID string,
) string {
	return i.messages[ledgerrow.ScopedKey(scope, messageID)].whole
}

func fuller(
	text,
	next string,
) string {
	extends := len(next) > len(text) && strings.HasPrefix(next, text)
	if text == "" || extends {
		return next
	}
	return text
}
