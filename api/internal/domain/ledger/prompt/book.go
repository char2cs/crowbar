package prompt

import (
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Book struct {
	receipts map[string]Prompt
	pending  []string
	joined   []string
	last     string
}

func (b Book) Clone() Book {
	b.receipts = maps.Clone(b.receipts)
	b.pending = slices.Clone(b.pending)
	b.joined = slices.Clone(b.joined)
	return b
}

func (b *Book) Receive(r ledgerrow.Row) {
	body, err := ledgerrow.DecodeBody[UserMessage](r)
	fromCrowbar := body.Origin == OriginCrowbar && body.RequestID != ""
	if err == nil && body.Origin == OriginProvider {
		b.joined = nil
	}
	if err != nil || !fromCrowbar {
		return
	}
	if _, seen := b.receipts[body.RequestID]; seen {
		return
	}
	if b.receipts == nil {
		b.receipts = map[string]Prompt{}
	}
	b.receipts[body.RequestID] = Prompt{
		RequestID: body.RequestID, TurnID: r.TurnID, Text: body.Text, Dispatch: body.Dispatch,
		Delivery: body.Delivery, RunnerID: body.RunnerID, Status: StatusPending, At: r.At,
		Sender: body.Sender.OrPerson(),
	}
	b.pending = append(b.pending, body.RequestID)
	b.last = body.RequestID
}

func (b *Book) Deliver(requestID string) {
	if at := slices.Index(b.joined, requestID); at >= 0 {
		p := b.receipts[requestID]
		p.Status, p.Consumed, p.Reason = StatusDelivered, false, ""
		b.receipts[requestID], b.joined = p, b.joined[at+1:]
		return
	}
	b.advance(requestID, func(p *Prompt) {
		p.Status = StatusDelivered
		b.joined = nil
	})
}

func (b *Book) Settle(r ledgerrow.Row) {
	body, err := ledgerrow.DecodeBody[Settled](r)
	if err != nil {
		return
	}
	b.advance(body.RequestID, func(p *Prompt) {
		p.Status, p.Consumed, p.Reason = StatusSettled, body.Consumed, body.Reason
		if body.Reason == ReasonJoinedTurn {
			b.joined = append(b.joined, body.RequestID)
		}
	})
}

func (b *Book) advance(
	requestID string,
	move func(*Prompt),
) {
	p, ok := b.receipts[requestID]
	if !ok || p.Status != StatusPending {
		return
	}
	move(&p)
	b.receipts[requestID] = p
	b.pending = slices.DeleteFunc(b.pending, func(id string) bool { return id == requestID })
}

func (b Book) SentBy(
	author background.Author,
) bool {
	sentByAuthor := func(p Prompt) bool { return p.Sender == author }
	return slices.ContainsFunc(slices.Collect(maps.Values(b.receipts)), sentByAuthor)
}

func (b Book) Last() (
	Prompt,
	bool,
) {
	return b.Receipt(b.last)
}

func (b Book) Waiting() bool { return len(b.pending) > 0 }

func (b Book) Pending() []Prompt { return b.receiptsOf(b.pending) }

func (b Book) Joined() []Prompt { return b.receiptsOf(b.joined) }

func (b Book) receiptsOf(ids []string) (out []Prompt) {
	out = make([]Prompt, 0, len(ids))
	for _, id := range ids {
		out = append(out, b.receipts[id])
	}
	return out
}

func (b Book) Receipt(requestID string) (
	Prompt,
	bool,
) {
	p, ok := b.receipts[requestID]
	return p, ok
}
