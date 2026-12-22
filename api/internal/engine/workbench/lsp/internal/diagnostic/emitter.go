package diagnostic

import "github.com/char2cs/crowbar/api/internal/domain/event"

type Emitter interface {
	Signal(
		sig event.Signal,
	)
}
