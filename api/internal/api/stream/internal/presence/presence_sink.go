package presence

import "github.com/char2cs/crowbar/api/internal/domain/event"

type PresenceSink interface {
	Publish(
		f event.Frame,
	)
}
