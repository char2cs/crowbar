package stream

import "github.com/char2cs/crowbar/api/internal/domain/event"

type ReadSnapshot struct {
	Frames []event.Frame
	Unread []string
	Cursor ReadCursor
}
