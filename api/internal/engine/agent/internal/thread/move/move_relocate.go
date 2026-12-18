package move

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type MoveRelocate struct {
	ThreadID string
	Cwd      string
}

func (c MoveRelocate) AggregateID() string  { return c.ThreadID }
func (c MoveRelocate) EventName() string    { return record.EventPrefix + "relocated." + c.ThreadID }
func (c MoveRelocate) ShouldSnapshot() bool { return false }

func (c MoveRelocate) Validate(
	current *record.Record,
) error {
	if err := record.RequireRecord(current, "relocate"); err != nil {
		return err
	}
	if c.Cwd == "" {
		return fmt.Errorf("relocate: missing directory: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c MoveRelocate) EmitEvent(
	current *record.Record,
) record.Record {
	next := *current
	next.Cwd = c.Cwd
	return next
}
