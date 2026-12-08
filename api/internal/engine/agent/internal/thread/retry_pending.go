package thread

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
)

type RetryPending struct {
	ThreadID string
}

func (c RetryPending) AggregateID() string  { return c.ThreadID }
func (c RetryPending) EventName() string    { return eventPrefix + "retried." + c.ThreadID }
func (c RetryPending) ShouldSnapshot() bool { return false }

func (c RetryPending) Validate(
	current *Record,
) error {
	if err := requireRecord(current, "retry"); err != nil {
		return err
	}
	if stateOf(*current) != StateFailed {
		return fmt.Errorf("retry: not failed: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c RetryPending) EmitEvent(
	current *Record,
) Record {
	next := *current
	next.State = StatePending
	next.Reason = ""
	return next
}
