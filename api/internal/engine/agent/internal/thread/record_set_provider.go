package thread

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"
)

type RecordSetProvider struct {
	ThreadID   string
	ProviderID string
}

func (c RecordSetProvider) AggregateID() string  { return c.ThreadID }
func (c RecordSetProvider) EventName() string    { return eventPrefix + "provider_set." + c.ThreadID }
func (c RecordSetProvider) ShouldSnapshot() bool { return false }

func (c RecordSetProvider) Validate(
	current *Record,
) error {
	if err := requireRecord(current, "set provider"); err != nil {
		return err
	}
	if c.ProviderID == "" {
		return fmt.Errorf("set provider: empty provider: %w", asynxModels.ErrValidation)
	}
	if current.ProviderID == c.ProviderID {
		return fmt.Errorf("set provider: unchanged: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c RecordSetProvider) EmitEvent(
	current *Record,
) Record {
	next := *current
	next.ProviderID = c.ProviderID
	return next
}
