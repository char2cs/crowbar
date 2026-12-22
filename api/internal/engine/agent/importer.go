package agent

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/creation"

	threadthread "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Importer struct {
	thread *threadthread.Thread
}

func newImporter(
	stage *graph.Built,
) *Importer {
	return &Importer{thread: stage.Thread}
}

func (i *Importer) Put(
	ctx context.Context,
	imported ImportedThread,
) error {
	spec := creation.ImportSpec{
		ID:                      imported.ID.String(),
		SpaceID:                 imported.Space,
		Folder:                  imported.Placement.Folder,
		ParentThread:            imported.Placement.ParentThread.String(),
		Order:                   imported.Placement.Order,
		Title:                   imported.Title,
		TitleLocked:             imported.TitleLocked,
		CreatedAt:               imported.CreatedAt,
		Cwd:                     imported.Cwd,
		ProviderID:              imported.ProviderID,
		Model:                   imported.Model,
		Effort:                  imported.Effort,
		PermissionLevel:         imported.PermissionLevel,
		PermissionLevelExplicit: imported.PermissionLevelExplicit,
		Surface:                 imported.Surface,
	}
	if _, err := i.thread.Import(ctx, spec); err != nil {
		return fmt.Errorf("agent: import: put %s: %w", imported.ID, err)
	}
	return nil
}

func (i *Importer) MintOwner(
	ctx context.Context,
	owner ImportedOwner,
) error {
	spec := creator.Spec{ID: owner.ID.String(), SpaceID: owner.Space, Folder: owner.Folder}
	if _, err := i.thread.Mint(ctx, spec); err != nil {
		return fmt.Errorf("agent: import: mint owner %s: %w", owner.ID, err)
	}
	return nil
}
