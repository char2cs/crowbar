package naming

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/rule"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type folderRenamer struct {
	folders    Folders
	extensions Extensions
	owners     rule.Owners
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
	folders Folders,
	extensions Extensions,
	owners rule.Owners,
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
) Renamer {
	return &folderRenamer{folders: folders, extensions: extensions, owners: owners, actions: actions}
}

func (r *folderRenamer) Rename(
	ctx context.Context,
	space string,
	id string,
	label string,
) error {
	held, err := r.folders.Tree(ctx, space)
	if err != nil {
		return fmt.Errorf("structure: rename folder %s: tree: %w", id, err)
	}
	stored, found := held.Tree.Folder(id)
	if !found {
		return fmt.Errorf("structure: rename folder %s: %w", id, problem.ErrNotFound)
	}
	if stored.Owner().IsUser() {
		return r.renameOwnRow(ctx, space, id, label)
	}
	return r.handOver(ctx, space, stored, label)
}

func (r *folderRenamer) renameOwnRow(
	ctx context.Context,
	space string,
	id string,
	label string,
) error {
	if _, err := r.folders.Rename(ctx, space, id, label); err != nil {
		return fmt.Errorf("structure: rename folder %s: %w", id, err)
	}
	return nil
}

func (r *folderRenamer) handOver(
	ctx context.Context,
	space string,
	stored domainfolder.Folder,
	label string,
) error {
	owner := rule.OwnerOf(stored)
	action, declared := r.extensions.RenameAction(owner)
	if !declared {
		return fmt.Errorf("structure: rename folder %s: %w", stored.ID, ErrRenameNotOffered)
	}
	if err := rule.RequireOwnerOn(r.owners, stored); err != nil {
		return fmt.Errorf("structure: rename folder %s: %w", stored.ID, err)
	}
	values, err := json.Marshal(renameValues{Name: label})
	if err != nil {
		return fmt.Errorf("structure: rename folder %s: values: %w", stored.ID, err)
	}
	call := rule.FolderCall(ctx, space, stored)
	if _, err = r.actions.Action(ctx, owner, action, event.UserOrigin(), call, string(values)); err != nil {
		return fmt.Errorf("structure: rename folder %s: %s %s: %w", stored.ID, owner, action, err)
	}
	return nil
}
