package structure

import (
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type ruleQuiet func(thread thread.ID) bool

func (q ruleQuiet) IsWorking(
	thread thread.ID,
) bool {
	return q(thread)
}

func never(
	_ thread.ID,
) bool {
	return false
}
