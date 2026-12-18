package keepalive

import "time"

type KeepalivePinger interface {
	WriteControl(
		messageType int,
		data []byte,
		deadline time.Time,
	) error
}
