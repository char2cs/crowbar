package double

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
)

var ErrDriver = errors.New("driver down")

type SentCall struct {
	Op     string
	Fields map[string]any
}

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
