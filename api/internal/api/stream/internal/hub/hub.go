package hub

import (
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport/connection"
)

type Hub interface {
	Open(c *connection.Link) (session transport.Session, err error)
}
