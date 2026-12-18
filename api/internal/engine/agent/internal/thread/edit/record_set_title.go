package edit

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

const UserTitleSource = "user"

type SetTitle struct {
	ThreadID string
	Title    string
	Source   string
}

func (c SetTitle) AggregateID() string  { return c.ThreadID }
func (c SetTitle) EventName() string    { return record.EventPrefix + "title_set." + c.ThreadID }
func (c SetTitle) ShouldSnapshot() bool { return false }

func (c SetTitle) Validate(
	current *record.Record,
) error {
	if err := record.RequireRecord(current, "set title"); err != nil {
		return err
	}
	rejected := current.TitleLocked && c.Source != UserTitleSource
	if rejected {
		return fmt.Errorf("set title: title locked, non-user source rejected: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c SetTitle) EmitEvent(
	current *record.Record,
) record.Record {
	next := *current
	next.Title = c.Title
	if c.Source == UserTitleSource {
		next.TitleLocked = true
	}
	return next
}
