package topic

import (
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type Snapshot struct {
	Frames []wire.Frame
	Unread []string
	Cursor Cursor
}
