package presence

import (
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type Sink interface {
	Publish(
		f wire.Frame,
	)
}
