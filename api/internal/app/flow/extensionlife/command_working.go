package extensionlife

import "github.com/char2cs/crowbar/api/internal/domain"

type commandWorking func(thread domain.ThreadID) bool

func (w commandWorking) IsWorking(
	thread domain.ThreadID,
) bool {
	return w(thread)
}

func never(
	_ domain.ThreadID,
) bool {
	return false
}
