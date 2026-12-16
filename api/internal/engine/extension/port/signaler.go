package port

import "github.com/char2cs/crowbar/api/internal/domain/event"

type Signaler interface {
	Signal(
		sig event.Signal,
	)
}
