package thread

import (
	"fmt"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type RecordImport struct {
	Spec ImportSpec
}

func (c RecordImport) AggregateID() string  { return c.Spec.ID }
func (c RecordImport) EventName() string    { return eventPrefix + "imported." + c.Spec.ID }
func (c RecordImport) ShouldSnapshot() bool { return false }

func (c RecordImport) Validate(
	current *Record,
) error {
	if current != nil {
		return problem.New(problem.IDConflict, fmt.Sprintf("thread %s already exists", c.Spec.ID))
	}
	if c.Spec.ID == "" || c.Spec.SpaceID == "" {
		return fmt.Errorf("import thread: missing ids: %w", asynxModels.ErrValidation)
	}
	return nil
}

func (c RecordImport) EmitEvent(
	_ *Record,
) Record {
	return Record{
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
		State:                   StateReady,
	}
}
