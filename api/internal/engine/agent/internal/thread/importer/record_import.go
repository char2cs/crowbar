package importer

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/state"
)

type Import struct {
	Spec Spec
}

func (c Import) AggregateID() string  { return c.Spec.ID }
func (c Import) EventName() string    { return record.EventPrefix + "imported." + c.Spec.ID }
func (c Import) ShouldSnapshot() bool { return false }

func (c Import) Validate(
	current *record.Record,
) error {
	if current != nil {
		return problem.New(problem.IDConflict, fmt.Sprintf("thread %s already exists", c.Spec.ID))
	}
	if c.Spec.ID == "" || c.Spec.SpaceID == "" {
		return fmt.Errorf("import thread: missing ids: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c Import) EmitEvent(
	_ *record.Record,
) record.Record {
	return record.Record{
		ID:                      c.Spec.ID,
		SpaceID:                 c.Spec.SpaceID,
		Title:                   c.Spec.Title,
		TitleLocked:             c.Spec.TitleLocked,
		CreatedAt:               c.Spec.CreatedAt,
		Cwd:                     c.Spec.Cwd,
		ProviderID:              c.Spec.ProviderID,
		Model:                   c.Spec.Model,
		Effort:                  c.Spec.Effort,
		PermissionLevel:         c.Spec.PermissionLevel,
		PermissionLevelExplicit: c.Spec.PermissionLevelExplicit,
		Surface:                 c.Spec.Surface,
		State:                   state.Ready,
	}
}
