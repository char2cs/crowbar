package command

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	asynxModels "github.com/char2cs/asynx/models"
)

type SetProvider struct {
	ThreadID   string
	ProviderID string
}

func (c SetProvider) AggregateID() string  { return c.ThreadID }
func (c SetProvider) EventName() string    { return record.EventPrefix + "provider_set." + c.ThreadID }
func (c SetProvider) ShouldSnapshot() bool { return false }

func (c SetProvider) Validate(
	current *record.Record,
) error {
	if err := record.Require(current, "set provider"); err != nil {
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

func (c SetProvider) EmitEvent(
	current *record.Record,
) record.Record {
	next := *current
	next.ProviderID = c.ProviderID
	return next
}
