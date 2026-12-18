package presence

import "github.com/char2cs/crowbar/api/internal/domain/event"

type Sink interface {
	Publish(
		f event.Frame,
	)
}
