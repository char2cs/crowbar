package structure

import "github.com/char2cs/crowbar/api/internal/domain"

type guardIdle func(thread domain.ThreadID) bool

func (g guardIdle) IsWorking(
	thread domain.ThreadID,
) bool {
	return g(thread)
}

func none(
	_ domain.ThreadID,
) bool {
	return false
}
