package agent

import (
	"context"
	"fmt"

	threadthread "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/create"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/importer"
)

type Importer struct {
	thread *threadthread.Thread
}

func newImporter(
	stage *stages,
) *Importer {
	return &Importer{thread: stage.thread}
}

func (i *Importer) Put(
	ctx context.Context,
	imported ImportedThread,
) error {
	spec := importer.Spec{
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
	spec := create.Spec{ID: owner.ID.String(), SpaceID: owner.Space, Folder: owner.Folder}
	if _, err := i.thread.Mint(ctx, spec); err != nil {
		return fmt.Errorf("agent: import: mint owner %s: %w", owner.ID, err)
	}
	return nil
}
