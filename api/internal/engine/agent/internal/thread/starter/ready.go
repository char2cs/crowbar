package starter

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	asynxModels "github.com/char2cs/asynx/models"
)

var errStarted = errors.New("start: already started")

type Ready struct {
	ThreadID string
}

func (c Ready) AggregateID() string  { return c.ThreadID }
func (c Ready) EventName() string    { return record.EventPrefix + "ready." + c.ThreadID }
func (c Ready) ShouldSnapshot() bool { return false }

func (c Ready) Validate(
	current *record.Record,
) error {
	if err := record.Require(current, "start"); err != nil {
		return err
	}
	if record.StateOf(*current) == record.StateReady {
		return fmt.Errorf("%w: %w", errStarted, asynxModels.ErrValidation)
	}
	if record.StateOf(*current) != record.StatePending {
		return fmt.Errorf("start: not pending: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c Ready) EmitEvent(
	current *record.Record,
) record.Record {
	next := *current
	next.State = record.StateReady
	next.Reason = ""
	return next
}
