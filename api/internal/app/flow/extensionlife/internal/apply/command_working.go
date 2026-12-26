package apply

import (
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type CommandWorking func(id thread.ID) bool

func (w CommandWorking) IsWorking(
	id thread.ID,
) bool {
	return w(id)
}

func Never(
	_ thread.ID,
) bool {
	return false
}
