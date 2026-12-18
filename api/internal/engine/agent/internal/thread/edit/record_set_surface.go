package edit

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type SetSurface struct {
	ThreadID string
	Surface  string
}

func (c SetSurface) AggregateID() string  { return c.ThreadID }
func (c SetSurface) EventName() string    { return record.EventPrefix + "surface_set." + c.ThreadID }
func (c SetSurface) ShouldSnapshot() bool { return false }

func (c SetSurface) Validate(
	current *record.Record,
) error {
	if err := record.RequireRecord(current, "set surface"); err != nil {
		return err
	}
	if !record.KnownSurface(c.Surface) {
		return fmt.Errorf("set surface: unknown surface %q: %w", c.Surface, asynxModels.ErrValidation)
	}
	return nil
}

func (c SetSurface) EmitEvent(
	current *record.Record,
) record.Record {
	next := *current
	next.Surface = c.Surface
	return next
}
