package read

import "github.com/char2cs/crowbar/api/internal/domain/event"

type Snapshot struct {
	Frames []event.Frame
	Unread []string
	Cursor Cursor
}
