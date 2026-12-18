package dispatch

import (
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/conn"
)

type HandlerHub interface {
	Open(
		c *conn.Connection,
	) (
		DispatchSession,
		error,
	)
}
