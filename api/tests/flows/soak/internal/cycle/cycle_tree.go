package cycle

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
)

func treeCycle(
	ctx context.Context,
	flow harness.Flow,
) (
	err error,
) {
	space := map[string]any{"projectId": flow.Targets.Space}
	created, err := flow.Caller.Call(ctx, "home.folder.create", map[string]any{"projectId": flow.Targets.Space, "name": uuid.NewString()})
	if err != nil {
		return fmt.Errorf("tree cycle: %w", err)
	}
	var folder struct {
		ID string `json:"id"`
	}
	if err = created.Data(&folder); err != nil {
		return fmt.Errorf("tree cycle: %w", err)
	}
	rename := map[string]any{"projectId": flow.Targets.Space, "folderId": folder.ID, "name": uuid.NewString()}
	_, renameErr := flow.Caller.Call(ctx, "home.folder.update", rename)
	_, readErr := flow.Caller.Call(ctx, "home.file.tree", space)
	remove := map[string]any{"projectId": flow.Targets.Space, "folderId": folder.ID}
	_, removeErr := flow.Caller.Call(context.WithoutCancel(ctx), "home.folder.delete", remove)
	return errors.Join(wrapCycle("tree", renameErr), wrapCycle("tree", readErr), wrapCycle("tree", removeErr))
}
