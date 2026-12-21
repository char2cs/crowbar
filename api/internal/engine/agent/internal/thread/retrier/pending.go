package retrier

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	asynxModels "github.com/char2cs/asynx/models"
)

type Pending struct {
	ThreadID string
}

func (c Pending) AggregateID() string  { return c.ThreadID }
func (c Pending) EventName() string    { return record.EventPrefix + "retried." + c.ThreadID }
func (c Pending) ShouldSnapshot() bool { return false }

func (c Pending) Validate(
	current *record.Record,
) error {
	if err := record.Require(current, "retry"); err != nil {
		return err
	}
	if record.StateOf(*current) != record.StateFailed {
		return fmt.Errorf("retry: not failed: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c Pending) EmitEvent(
	current *record.Record,
) record.Record {
	next := *current
	next.State = record.StatePending
	next.Reason = ""
	return next
}
