package stream

import (
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type ReadSnapshot struct {
	Frames []wire.Frame
	Unread []string
	Cursor ReadCursor
}
