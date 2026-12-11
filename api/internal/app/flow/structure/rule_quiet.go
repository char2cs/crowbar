package structure

import "github.com/char2cs/crowbar/api/internal/domain"

type ruleQuiet func(thread domain.ThreadID) bool

func (q ruleQuiet) IsWorking(
	thread domain.ThreadID,
) bool {
	return q(thread)
}

func never(
	_ domain.ThreadID,
) bool {
	return false
}
