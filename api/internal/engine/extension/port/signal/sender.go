package signal

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type Sender interface {
	Signal(
		sig event.Signal,
	)
}
