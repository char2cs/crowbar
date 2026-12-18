package double

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
)

type StubCaller struct {
	Reply wire.Reply
	Err   error
	Sent  []SentCall
}

func (s *StubCaller) Call(
	_ context.Context,
	op string,
	fields map[string]any,
) (
	wire.Reply,
	error,
) {
	s.Sent = append(s.Sent, SentCall{Op: op, Fields: fields})
	return s.Reply, s.Err
}
