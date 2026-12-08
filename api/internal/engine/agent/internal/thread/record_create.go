package thread

import (
	"fmt"
	"time"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type RecordCreate struct {
	ID         string
	SpaceID    string
	Cwd        string
	Surface    string
	ProviderID string
	State      string
	Prompt     string
	Now        time.Time
}

func (c RecordCreate) AggregateID() string  { return c.ID }
func (c RecordCreate) EventName() string    { return eventPrefix + "created." + c.ID }
func (c RecordCreate) ShouldSnapshot() bool { return false }

func (c RecordCreate) Validate(
	current *Record,
) error {
	if current != nil {
		return problem.New(problem.IDConflict, fmt.Sprintf("thread %s already exists", c.ID))
	}
	if c.ID == "" || c.SpaceID == "" {
		return fmt.Errorf("create thread: missing ids: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c RecordCreate) EmitEvent(
	_ *Record,
) Record {
	return Record{
		ID:         c.ID,
		SpaceID:    c.SpaceID,
		Cwd:        c.Cwd,
		Surface:    c.Surface,
		ProviderID: c.ProviderID,
		State:      c.State,
		Prompt:     c.Prompt,
		CreatedAt:  c.Now,
	}
}
