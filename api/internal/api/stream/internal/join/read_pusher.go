package join

import (
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type Pusher interface {
	Push(
		f wire.Frame,
	) (
		accepted bool,
	)
	PushLive(
		f wire.Frame,
	) (
		accepted bool,
	)
}
