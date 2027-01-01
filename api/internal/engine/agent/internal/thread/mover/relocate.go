package mover

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	asynxModels "github.com/char2cs/asynx/models"
)

type Relocate struct {
	ThreadID string
	Cwd      string
}

func (c Relocate) AggregateID() string  { return c.ThreadID }
func (c Relocate) EventName() string    { return record.EventPrefix + "relocated." + c.ThreadID }
func (c Relocate) ShouldSnapshot() bool { return false }

func (c Relocate) Validate(
	current *record.Record,
) error {
	if err := record.Require(current, "relocate"); err != nil {
		return err
	}
	works := record.StateOf(*current) == record.StateReady
	if c.Cwd == "" && works {
		return fmt.Errorf("relocate: missing directory: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c Relocate) EmitEvent(
	current *record.Record,
) record.Record {
	next := *current
	next.Cwd = c.Cwd
	return next
}
