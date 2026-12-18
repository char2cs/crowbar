package edit

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type SetPermissionLevel struct {
	ThreadID string
	Level    string
	Explicit bool
}

func (c SetPermissionLevel) AggregateID() string { return c.ThreadID }
func (c SetPermissionLevel) EventName() string {
	return record.EventPrefix + "permission_level_set." + c.ThreadID
}
func (c SetPermissionLevel) ShouldSnapshot() bool { return false }

func (c SetPermissionLevel) Validate(
	current *record.Record,
) error {
	if err := record.RequireRecord(current, "set permission level"); err != nil {
		return err
	}
	if c.Level == "" {
		return fmt.Errorf("set permission level: missing level: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c SetPermissionLevel) EmitEvent(
	current *record.Record,
) record.Record {
	next := *current
	next.PermissionLevel = c.Level
	next.PermissionLevelExplicit = c.Explicit
	return next
}
