package retrial

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/rule"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

type folderRetrier struct {
	extensions Extensions
	actions    interface {
		Action(
			ctx context.Context,
			id extension.ID,
			action string,
			origin event.Origin,
			call shape.CallContext,
			values string,
		) (
			result wittypes.ActionResult,
			err error,
		)
	}
}

func New(
	extensions Extensions,
	actions interface {
		Action(
			ctx context.Context,
			id extension.ID,
			action string,
			origin event.Origin,
			call shape.CallContext,
			values string,
		) (
			result wittypes.ActionResult,
			err error,
		)
	},
) FolderRetry {
	return &folderRetrier{extensions: extensions, actions: actions}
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
	call := rule.FolderCall(ctx, held.Space, held)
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
