package structure

import (
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type guardIdle func(thread thread.ID) bool

func (g guardIdle) IsWorking(
	thread thread.ID,
) bool {
	return g(thread)
}

func none(
	_ thread.ID,
) bool {
	return false
}
