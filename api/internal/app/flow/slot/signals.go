package slot

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type Signals interface {
	Signal(
		sig event.Signal,
	)
}
