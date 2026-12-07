package terminal

import "time"

type OutputWriter interface {
	WriteMessage(
		messageType int,
		data []byte,
	) error
	SetWriteDeadline(
		deadline time.Time,
	) error
	Close() error
}
