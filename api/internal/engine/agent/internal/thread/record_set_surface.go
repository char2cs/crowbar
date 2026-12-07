package thread

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
)

type RecordSetSurface struct {
	ThreadID string
	Surface  string
}

func (c RecordSetSurface) AggregateID() string  { return c.ThreadID }
func (c RecordSetSurface) EventName() string    { return eventPrefix + "surface_set." + c.ThreadID }
func (c RecordSetSurface) ShouldSnapshot() bool { return false }

func (c RecordSetSurface) Validate(
	current *Record,
) error {
	if err := requireRecord(current, "set surface"); err != nil {
		return err
	}
	if !KnownSurface(c.Surface) {
		return fmt.Errorf("set surface: unknown surface %q: %w", c.Surface, asynxModels.ErrValidation)
	}
	return nil
}

func (c RecordSetSurface) EmitEvent(
	current *Record,
) Record {
	next := *current
	next.Surface = c.Surface
	return next
}
