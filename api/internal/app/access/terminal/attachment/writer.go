package attachment

import "time"

type Writer interface {
	WriteMessage(
		messageType int,
		data []byte,
	) error
	SetWriteDeadline(
		deadline time.Time,
	) error
	Close() error
}
