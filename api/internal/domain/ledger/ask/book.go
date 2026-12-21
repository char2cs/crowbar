package ask

import (
	"cmp"
	"encoding/json"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/activity"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Book struct {
	asks map[string]Pending
}

func (b Book) Clone() Book {
	return Book{asks: maps.Clone(b.asks)}
}

func (b *Book) Open(r ledgerrow.Row) {
	body, err := ledgerrow.DecodeBody[Ask](r)
	if err != nil {
		return
	}
	if b.asks == nil {
		b.asks = map[string]Pending{}
	}
	b.asks[body.AskID] = Pending{Ask: body, TurnID: r.TurnID, Scope: r.Scope, Seq: r.Seq, At: r.At}
}

func (b *Book) Resolve(r ledgerrow.Row) {
	if body, err := ledgerrow.DecodeBody[Resolved](r); err == nil {
		delete(b.asks, body.AskID)
	}
}

func (b *Book) Abandon(which func(Pending) bool) {
	maps.DeleteFunc(b.asks, func(
		_ string,
		a Pending,
	) bool {
		return which(a)
	})
}

func (b Book) Get(askID string) (
	Pending,
	bool,
) {
	p, ok := b.asks[askID]
	return p, ok
}

func (b Book) Pending() (out []Pending) {
	out = make([]Pending, 0, len(b.asks))
	for _, a := range b.asks {
		out = append(out, a)
	}
	slices.SortFunc(out, func(
		a,
		c Pending,
	) int {
		return cmp.Compare(a.Seq, c.Seq)
	})
	return out
}

func (b Book) Choices(chatID string) (out []activity.Choice) {
	for _, p := range b.Pending() {
		if p.Kind == "" {
			continue
		}
		c := activity.Choice{
			ID: p.AskID, TurnID: p.TurnID, ChatID: chatID, Seq: p.Seq, Kind: p.Kind,
			PromptID: p.PromptID, ToolID: p.ToolID, ToolName: p.ToolName, Title: p.Title,
			ToolTarget: p.ToolTarget, MCPServer: p.MCPServer,
			Question: p.Question, Mode: p.Mode, Multi: p.Multi, At: p.At,
			Options:   decoded[[]activity.ChoiceOption](p.Options),
			Questions: decoded[[]activity.ChoiceQuestion](p.Questions),
		}
		if len(p.Schema) > 0 {
			c.Schema = string(p.Schema)
		}
		out = append(out, c)
	}
	return out
}

func decoded[T any](raw json.RawMessage) (v T) {
	if err := json.Unmarshal(raw, &v); err != nil {
		var none T
		return none
	}
	return v
}

func (b Book) Same(
	scope string,
	a Ask,
) (
	string,
	bool,
) {
	for _, p := range b.Pending() {
		foreign := p.Scope != scope || p.Event != a.Event
		if foreign || otherInput(a, p.Ask) {
			continue
		}
		tooled := a.ToolID != "" || p.ToolID != ""
		if tooled && p.ToolID != a.ToolID {
			continue
		}
		if tooled || sameContent(a, p) {
			return p.AskID, true
		}
	}
	return "", false
}

func sameContent(
	a Ask,
	p Pending,
) bool {
	samePrompt := p.PromptID == a.PromptID && p.ToolName == a.ToolName
	return samePrompt && p.Question == a.Question && p.Title == a.Title
}

func otherInput(
	a,
	b Ask,
) bool {
	return a.InputKey != "" && b.InputKey != "" && a.InputKey != b.InputKey
}

func (b Book) OfTool(
	scope,
	toolID string,
) (ids []string) {
	for _, p := range b.Pending() {
		if p.Scope == scope && p.ToolID == toolID {
			ids = append(ids, p.AskID)
		}
	}
	return ids
}
