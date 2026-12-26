package transport

import (
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport/connection"
)

type HandlerHub interface {
	Open(
		c *connection.Link,
	) (
		Session,
		error,
	)
}
