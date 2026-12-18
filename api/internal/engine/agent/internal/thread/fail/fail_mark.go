package fail

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

type Mark struct {
	ThreadID string
	Reason   string
}

func (c Mark) AggregateID() string  { return c.ThreadID }
func (c Mark) EventName() string    { return record.EventPrefix + "failed." + c.ThreadID }
func (c Mark) ShouldSnapshot() bool { return false }

func (c Mark) Validate(
	current *record.Record,
) error {
	if err := record.RequireRecord(current, "fail"); err != nil {
		return err
	}
	if state.Of(*current) == state.Failed {
		return fmt.Errorf("fail: already failed: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c Mark) EmitEvent(
	current *record.Record,
) record.Record {
	next := *current
	next.State = state.Failed
	next.Reason = c.Reason
	return next
}
