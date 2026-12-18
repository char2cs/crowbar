package start

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

type Ready struct {
	ThreadID string
}

func (c Ready) AggregateID() string  { return c.ThreadID }
func (c Ready) EventName() string    { return record.EventPrefix + "ready." + c.ThreadID }
func (c Ready) ShouldSnapshot() bool { return false }

func (c Ready) Validate(
	current *record.Record,
) error {
	if err := record.RequireRecord(current, "start"); err != nil {
		return err
	}
	if state.Of(*current) != state.Pending {
		return fmt.Errorf("start: not pending: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c Ready) EmitEvent(
	current *record.Record,
) record.Record {
	next := *current
	next.State = state.Ready
	next.Reason = ""
	return next
}
