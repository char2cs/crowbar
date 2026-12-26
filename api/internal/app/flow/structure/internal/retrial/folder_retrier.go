package retrial

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/rule"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

type folderRetrier struct {
	extensions Extensions
	actions    Actions
	spaces     Spaces
}

func New(
	extensions Extensions,
	actions Actions,
	spaces Spaces,
) FolderRetry {
	return &folderRetrier{extensions: extensions, actions: actions, spaces: spaces}
}

func (f *folderRetrier) Run(
	ctx context.Context,
	task owned.Task,
) error {
	held := task.Folder
	owner := rule.OwnerOf(held)
	action, declared := f.extensions.RetryAction(owner)
	if !declared {
		return fmt.Errorf("structure: retry folder %s: %w", held.ID, ErrRetryNotOffered)
	}
	space, err := f.spaces.Get(ctx, held.Space)
	if err != nil {
		return fmt.Errorf("structure: retry folder %s: space %s: %w", held.ID, held.Space, err)
	}
	call := rule.FolderCall(ctx, space, held)
	call.RetryOf = shape.FolderKey(held.OwnerKey)
	call.IdempotencyKey = task.Key
	call.RetryState = task.State
	call.Operation = task.Operation.ID
	return f.invoke(ctx, owner, action, task.Origin, call)
}

func (f *folderRetrier) invoke(
	ctx context.Context,
	owner extension.ID,
	action string,
	origin event.Origin,
	call shape.CallContext,
) error {
	if _, err := f.actions.Action(ctx, owner, action, origin, call, "{}"); err != nil {
		return fmt.Errorf("structure: retry %s %s: %w", owner, action, err)
	}
	return nil
}
