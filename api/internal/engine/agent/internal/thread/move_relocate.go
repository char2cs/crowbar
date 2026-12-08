package thread

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
)

type MoveRelocate struct {
	ThreadID string
	Cwd      string
}

func (c MoveRelocate) AggregateID() string  { return c.ThreadID }
func (c MoveRelocate) EventName() string    { return eventPrefix + "relocated." + c.ThreadID }
func (c MoveRelocate) ShouldSnapshot() bool { return false }

func (c MoveRelocate) Validate(
	current *Record,
) error {
	if err := requireRecord(current, "relocate"); err != nil {
		return err
	}
	if c.Cwd == "" {
		return fmt.Errorf("relocate: missing directory: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c MoveRelocate) EmitEvent(
	current *Record,
) Record {
	next := *current
	next.Cwd = c.Cwd
	return next
}
