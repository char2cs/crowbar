package connection

import (
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type connOutgoing struct {
	frame wire.Frame
	live  bool
}
