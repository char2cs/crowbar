package dispatch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/conn"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func dispatch(
	ctx context.Context,
	session DispatchSession,
	c *conn.Connection,
	req event.Request,
) {
	switch req.Op {
	case event.OpSub:
		session.Sub(ctx, req)
	case event.OpUnsub:
		session.Unsub(req.Scope)
		c.Purge(req.Scope)
	default:
		c.Push(event.Errored(problem.Of(problem.New(problem.InvalidArgument, "stream: unknown op"))))
	}
}
