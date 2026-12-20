package hub

import (
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/conn"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/dispatch"
)

type Hub interface {
	Open(c *conn.Link) (session dispatch.Session, err error)
}
