package continuation

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type wait struct {
	owner     extension.ID
	topic     string
	onTimeout []byte
	deadline  time.Time
	done      chan struct{}
	settled   bool
	result    outcome
}

func (w *wait) openOn(
	owner extension.ID,
	topic string,
	now time.Time,
) bool {
	open := !w.settled && !now.After(w.deadline)
	mine := w.owner == owner && w.topic == topic
	return open && mine
}
