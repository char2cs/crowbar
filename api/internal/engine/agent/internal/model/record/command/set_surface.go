package command

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	asynxModels "github.com/char2cs/asynx/models"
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
	if err := record.Require(current, "set surface"); err != nil {
		return err
	}
	if !model.KnownSurface(c.Surface) {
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
