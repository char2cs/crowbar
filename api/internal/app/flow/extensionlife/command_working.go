package extensionlife

import (
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type commandWorking func(thread thread.ID) bool

func (w commandWorking) IsWorking(
	thread thread.ID,
) bool {
	return w(thread)
}

func never(
	_ thread.ID,
) bool {
	return false
}
