package stream

import (
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type PresenceSink interface {
	Publish(
		f wire.Frame,
	)
}
