package creation

import (
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/extension/threadflow"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type Create struct {
	ID              string
	SpaceID         string
	Cwd             string
	Surface         string
	ProviderID      string
	Model           string
	Effort          string
	PermissionLevel string
	State           string
	Prompt          string
	CreatedBy       string
	Background      bool
	Title           string
	Flow            threadflow.Ref
	Now             time.Time
}

func (c Create) AggregateID() string  { return c.ID }
func (c Create) EventName() string    { return record.EventPrefix + "created." + c.ID }
func (c Create) ShouldSnapshot() bool { return false }

func (c Create) Validate(
	current *record.Record,
) error {
	if current != nil {
		return problem.New(problem.IDConflict, fmt.Sprintf("thread %s already exists", c.ID))
	}
	if c.ID == "" || c.SpaceID == "" {
		return fmt.Errorf("create thread: missing ids: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c Create) EmitEvent(
	_ *record.Record,
) record.Record {
	return record.Record{
		ID:                      c.ID,
		SpaceID:                 c.SpaceID,
		Cwd:                     c.Cwd,
		Surface:                 c.Surface,
		ProviderID:              c.ProviderID,
		Model:                   c.Model,
		Effort:                  c.Effort,
		PermissionLevel:         c.PermissionLevel,
		PermissionLevelExplicit: c.PermissionLevel != "",
		State:                   c.State,
		Prompt:                  c.Prompt,
		CreatedBy:               c.CreatedBy,
		Background:              c.Background,
		Title:                   c.Title,
		TitleLocked:             c.Title != "",
		Flow:                    c.Flow,
		CreatedAt:               c.Now,
	}
}
