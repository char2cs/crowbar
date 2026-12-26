package transport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport/connection"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func dispatch(
	ctx context.Context,
	session Session,
	c *connection.Link,
	req wire.Request,
) {
	switch req.Op {
	case wire.OpSub:
		session.Sub(ctx, req)
	case wire.OpUnsub:
		session.Unsub(req.Scope)
		c.Purge(req.Scope)
	default:
		c.Push(wire.Errored(problem.Of(problem.New(problem.InvalidArgument, "stream: unknown op"))))
	}
}
