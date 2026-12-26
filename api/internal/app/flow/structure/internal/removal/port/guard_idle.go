package port

import (
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type GuardIdle func(id thread.ID) bool

func (g GuardIdle) IsWorking(
	id thread.ID,
) bool {
	return g(id)
}

func None(
	_ thread.ID,
) bool {
	return false
}
