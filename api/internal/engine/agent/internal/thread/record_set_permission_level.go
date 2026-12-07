package thread

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
)

type RecordSetPermissionLevel struct {
	ThreadID string
	Level    string
	Explicit bool
}

func (c RecordSetPermissionLevel) AggregateID() string { return c.ThreadID }
func (c RecordSetPermissionLevel) EventName() string {
	return eventPrefix + "permission_level_set." + c.ThreadID
}
func (c RecordSetPermissionLevel) ShouldSnapshot() bool { return false }

func (c RecordSetPermissionLevel) Validate(
	current *Record,
) error {
	if err := requireRecord(current, "set permission level"); err != nil {
		return err
	}
	if c.Level == "" {
		return fmt.Errorf("set permission level: missing level: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c RecordSetPermissionLevel) EmitEvent(
	current *Record,
) Record {
	next := *current
	next.PermissionLevel = c.Level
	next.PermissionLevelExplicit = c.Explicit
	return next
}
