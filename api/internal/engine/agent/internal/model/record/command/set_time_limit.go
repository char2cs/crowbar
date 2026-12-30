package command

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type SetTimeLimit struct {
	ThreadID string
	Limit    time.Duration
	Worked   time.Duration
}

func (c SetTimeLimit) AggregateID() string { return c.ThreadID }
func (c SetTimeLimit) EventName() string {
	return record.EventPrefix + "time_limit_set." + c.ThreadID
}
func (c SetTimeLimit) ShouldSnapshot() bool { return false }

func (c SetTimeLimit) Validate(
	current *record.Record,
) error {
	return record.Require(current, "set time limit")
}

func (c SetTimeLimit) EmitEvent(
	current *record.Record,
) record.Record {
	next := *current
	next.TimeLimit, next.Worked = c.Limit, c.Worked
	return next
}
