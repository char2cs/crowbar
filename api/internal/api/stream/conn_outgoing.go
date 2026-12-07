package stream

import "github.com/char2cs/crowbar/api/internal/domain/event"

type connOutgoing struct {
	frame event.Frame
	live  bool
}
