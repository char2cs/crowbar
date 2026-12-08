package thread

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
)

type StartReady struct {
	ThreadID string
}

func (c StartReady) AggregateID() string  { return c.ThreadID }
func (c StartReady) EventName() string    { return eventPrefix + "ready." + c.ThreadID }
func (c StartReady) ShouldSnapshot() bool { return false }

func (c StartReady) Validate(
	current *Record,
) error {
	if err := requireRecord(current, "start"); err != nil {
		return err
	}
	if stateOf(*current) != StatePending {
		return fmt.Errorf("start: not pending: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c StartReady) EmitEvent(
	current *Record,
) Record {
	next := *current
	next.State = StateReady
	next.Reason = ""
	return next
}
