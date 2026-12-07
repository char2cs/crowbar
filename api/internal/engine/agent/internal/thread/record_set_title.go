package thread

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
)

const userTitleSource = "user"

type RecordSetTitle struct {
	ThreadID string
	Title    string
	Source   string
}

func (c RecordSetTitle) AggregateID() string  { return c.ThreadID }
func (c RecordSetTitle) EventName() string    { return eventPrefix + "title_set." + c.ThreadID }
func (c RecordSetTitle) ShouldSnapshot() bool { return false }

func (c RecordSetTitle) Validate(
	current *Record,
) error {
	if err := requireRecord(current, "set title"); err != nil {
		return err
	}
	rejected := current.TitleLocked && c.Source != userTitleSource
	if rejected {
		return fmt.Errorf("set title: title locked, non-user source rejected: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c RecordSetTitle) EmitEvent(
	current *Record,
) Record {
	next := *current
	next.Title = c.Title
	if c.Source == userTitleSource {
		next.TitleLocked = true
	}
	return next
}
