package naming

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/naming/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/rule"
	"github.com/char2cs/crowbar/api/internal/domain/event"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type folderRenamer struct {
	folders    port.RenameFolders
	extensions port.RenameExtensions
	owners     rule.Owners
	actions    port.RenameActions
	spaces     port.RenameSpaces
}

func New(
	folders port.RenameFolders,
	extensions port.RenameExtensions,
	owners rule.Owners,
	actions port.RenameActions,
	spaces port.RenameSpaces,
) Renamer {
	return &folderRenamer{folders: folders, extensions: extensions, owners: owners, actions: actions, spaces: spaces}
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
	if stored.Options.Fixed {
		return row.Fixed("rename folder " + id)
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
	held, err := r.spaces.Get(ctx, space)
	if err != nil {
		return fmt.Errorf("structure: rename folder %s: space %s: %w", stored.ID, space, err)
	}
	call := rule.FolderCall(ctx, held, stored)
	if _, err = r.actions.Action(ctx, owner, action, event.UserOrigin(), call, string(values)); err != nil {
		return fmt.Errorf("structure: rename folder %s: %s %s: %w", stored.ID, owner, action, err)
	}
	return nil
}
