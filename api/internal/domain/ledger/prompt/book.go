package prompt

import (
	"maps"
	"slices"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Book struct {
	receipts map[string]Prompt
	pending  []string
}

func (b Book) Clone() Book {
	b.receipts = maps.Clone(b.receipts)
	b.pending = slices.Clone(b.pending)
	return b
}

func (b *Book) Receive(r ledgerrow.Row) {
	body, err := ledgerrow.DecodeBody[UserMessage](r)
	fromCrowbar := body.Origin == OriginCrowbar && body.RequestID != ""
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
	}
	b.pending = append(b.pending, body.RequestID)
}

func (b *Book) Deliver(requestID string) {
	b.advance(requestID, func(p *Prompt) { p.Status = StatusDelivered })
}

func (b *Book) Settle(r ledgerrow.Row) {
	body, err := ledgerrow.DecodeBody[Settled](r)
	if err != nil {
		return
	}
	b.advance(body.RequestID, func(p *Prompt) {
		p.Status, p.Consumed, p.Reason = StatusSettled, body.Consumed, body.Reason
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

func (b Book) Waiting() bool { return len(b.pending) > 0 }

func (b Book) Pending() (out []Prompt) {
	out = make([]Prompt, 0, len(b.pending))
	for _, id := range b.pending {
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
