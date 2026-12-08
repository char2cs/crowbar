package thread

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
)

type FailMark struct {
	ThreadID string
	Reason   string
}

func (c FailMark) AggregateID() string  { return c.ThreadID }
func (c FailMark) EventName() string    { return eventPrefix + "failed." + c.ThreadID }
func (c FailMark) ShouldSnapshot() bool { return false }

func (c FailMark) Validate(
	current *Record,
) error {
	if err := requireRecord(current, "fail"); err != nil {
		return err
	}
	if stateOf(*current) == StateFailed {
		return fmt.Errorf("fail: already failed: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c FailMark) EmitEvent(
	current *Record,
) Record {
	next := *current
	next.State = StateFailed
	next.Reason = c.Reason
	return next
}
