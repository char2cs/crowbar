package command

import "github.com/char2cs/crowbar/api/internal/domain"

type writerIdle func(thread domain.ThreadID) bool

func (i writerIdle) IsWorking(
	thread domain.ThreadID,
) bool {
	return i(thread)
}

func nobodyWorking(
	_ domain.ThreadID,
) bool {
	return false
}
