package keepalive

import "time"

type Pinger interface {
	WriteControl(
		messageType int,
		data []byte,
		deadline time.Time,
	) error
}
