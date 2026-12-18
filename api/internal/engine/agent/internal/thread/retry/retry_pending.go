package retry

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

type RetryPending struct {
	ThreadID string
}

func (c RetryPending) AggregateID() string  { return c.ThreadID }
func (c RetryPending) EventName() string    { return record.EventPrefix + "retried." + c.ThreadID }
func (c RetryPending) ShouldSnapshot() bool { return false }

func (c RetryPending) Validate(
	current *record.Record,
) error {
	if err := record.RequireRecord(current, "retry"); err != nil {
		return err
	}
	if state.Of(*current) != state.Failed {
		return fmt.Errorf("retry: not failed: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c RetryPending) EmitEvent(
	current *record.Record,
) record.Record {
	next := *current
	next.State = state.Pending
	next.Reason = ""
	return next
}
