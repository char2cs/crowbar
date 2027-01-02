package queue

import (
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Book struct {
	waiting   []Message
	withdrawn map[string]Withdrawal
	hold      *Hold
}

func (b Book) Clone() Book {
	b.waiting = slices.Clone(b.waiting)
	b.withdrawn = maps.Clone(b.withdrawn)
	return b
}

func (b *Book) Add(r row.Row) {
	body, err := row.DecodeBody[Message](r)
	if err != nil || b.IsWithdrawn(body.RequestID) {
		return
	}
	if _, waits := b.Of(body.RequestID); waits {
		return
	}
	if body.First {
		b.waiting = slices.Insert(b.waiting, 0, body)
		return
	}
	b.waiting = append(b.waiting, body)
}

func (b *Book) Hold(r row.Row) {
	body, err := row.DecodeBody[Hold](r)
	if err != nil {
		return
	}
	b.hold = nil
	if body.Phase == Held && len(b.waiting) > 0 {
		b.hold = &body
	}
}

func (b *Book) Close(requestID string) {
	b.waiting = slices.DeleteFunc(b.waiting, func(m Message) bool { return m.RequestID == requestID })
	b.Retry(requestID)
	if len(b.waiting) == 0 {
		b.hold = nil
	}
}

func (b *Book) Retry(requestID string) {
	hold, held := b.Held()
	about := requestID != "" && hold.RequestID == requestID
	if held && about {
		b.hold = nil
	}
}

func (b *Book) Fail(
	requestID string,
	reason string,
) {
	if b.hold == nil && len(b.waiting) > 0 {
		b.hold = &Hold{Phase: Held, RequestID: requestID, Reason: reason}
	}
}

func (b *Book) Withdraw(
	requestID string,
	takeBack string,
) {
	message, _ := b.Of(requestID)
	message.RequestID = requestID
	b.Close(requestID)
	if b.withdrawn == nil {
		b.withdrawn = map[string]Withdrawal{}
	}
	b.withdrawn[requestID] = Withdrawal{Message: message, TakeBack: takeBack}
}

func (b Book) Waiting() []Message { return slices.Clone(b.waiting) }

func (b Book) Of(requestID string) (
	Message,
	bool,
) {
	at := slices.IndexFunc(b.waiting, func(m Message) bool { return m.RequestID == requestID })
	if at < 0 {
		return Message{}, false
	}
	return b.waiting[at], true
}

func (b Book) Withdrawn(requestID string) (
	Withdrawal,
	bool,
) {
	taken, withdrawn := b.withdrawn[requestID]
	return taken, withdrawn
}

func (b Book) IsWithdrawn(requestID string) bool {
	_, withdrawn := b.withdrawn[requestID]
	return withdrawn
}

func (b Book) Held() (
	Hold,
	bool,
) {
	if b.hold == nil {
		return Hold{}, false
	}
	return *b.hold, true
}
