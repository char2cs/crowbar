package stream

import "github.com/char2cs/crowbar/api/internal/domain/event"

type ReadPusher interface {
	Push(
		f event.Frame,
	) (
		accepted bool,
	)
	PushLive(
		f event.Frame,
	) (
		accepted bool,
	)
}
