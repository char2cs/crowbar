package structure

import (
	"context"
	"fmt"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

type FolderRetry struct {
	extensions RetryExtensions
}

func NewFolderRetry(
	extensions RetryExtensions,
) *FolderRetry {
	return &FolderRetry{extensions: extensions}
}

func (f *FolderRetry) Run(
	ctx context.Context,
	task owned.Task,
) error {
	held := task.Folder
	owner := ownerOf(held)
	action, declared := f.extensions.RetryAction(owner)
	if !declared {
		return fmt.Errorf("structure: retry folder %s: %w", held.ID, ErrRetryNotOffered)
	}
	call := folderCall(ctx, held.Space, held)
	call.RetryOf = extension.FolderKey(held.OwnerKey)
	call.IdempotencyKey = task.Key
	call.RetryState = task.State
	call.Operation = task.Operation.ID
	return invokeRetry(ctx, f.extensions, owner, action, task.Origin, call)
}

func invokeRetry(
	ctx context.Context,
	extensions RetryExtensions,
	owner domainextension.ID,
	action string,
	origin origin.Origin,
	call extension.CallContext,
) error {
	if _, err := extensions.Action(ctx, owner, action, origin, call, "{}"); err != nil {
		return fmt.Errorf("structure: retry %s %s: %w", owner, action, err)
	}
	return nil
}
