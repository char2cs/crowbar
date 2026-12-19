package folder

import (
	"context"
	"fmt"
	"os"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrUnknownParent = problem.New(problem.InvalidArgument, "folder repository: the parent key names no folder of the owner")

type ExtensionFolders struct {
	repo *Repository
}

func NewExtensionFolders(
	repo *Repository,
) *ExtensionFolders {
	return &ExtensionFolders{repo: repo}
}

func (e *ExtensionFolders) List(
	ctx context.Context,
	owner extension.ID,
	spaceID string,
) (
	[]domainfolder.Folder,
	error,
) {
	held, err := e.repo.rows.Get(ctx, spaceID)
	if err != nil {
		return nil, fmt.Errorf("folder repository: list folders of %s: %w", owner, err)
	}
	return held.Tree.OwnedBy(domainfolder.ExtensionOwner(owner)), nil
}

func (e *ExtensionFolders) Upsert(
	ctx context.Context,
	owner extension.ID,
	spec owned.Spec,
	expectedRev uint64,
) (
	written domainfolder.Folder,
	err error,
) {
	held, err := e.repo.rows.Get(ctx, spec.SpaceID)
	if err != nil {
		return domainfolder.Folder{}, fmt.Errorf("folder repository: upsert %s: %w", spec.Key, err)
	}
	cmd, err := upsertCommand(held.Tree, domainfolder.ExtensionOwner(owner), spec, expectedRev)
	if err != nil {
		return domainfolder.Folder{}, fmt.Errorf("folder repository: upsert %s: %w", spec.Key, err)
	}
	tree, err := e.repo.Upsert(ctx, cmd)
	if err != nil {
		return domainfolder.Folder{}, err
	}
	written, _ = tree.Owned(cmd.Owner, spec.Key)
	return written, nil
}

func (e *ExtensionFolders) Remove(
	ctx context.Context,
	owner extension.ID,
	spaceID string,
	key domainfolder.Key,
) error {
	held, err := e.repo.rows.Get(ctx, spaceID)
	if err != nil {
		return fmt.Errorf("folder repository: remove %s: %w", key, err)
	}
	extensionOwner := domainfolder.ExtensionOwner(owner)
	stored, _ := held.Tree.Owned(extensionOwner, key)
	_, err = e.repo.Remove(ctx, command.OwnerRemove{
		Space:   spaceID,
		Owner:   extensionOwner,
		Key:     string(key),
		Removal: command.OwnerRemoval{InsidePrepare: true, PathExists: pathExists(stored.Path)},
		Working: idle(nil),
	})
	return err
}

func upsertCommand(
	tree tree.Tree,
	owner domainfolder.Owner,
	spec owned.Spec,
	expectedRev uint64,
) (
	cmd command.OwnerUpsert,
	err error,
) {
	parent, err := parentID(tree, owner, spec.Parent)
	if err != nil {
		return command.OwnerUpsert{}, err
	}
	id := owned.ReservedID(owner, spec.SpaceID, spec.Key)
	if stored, found := tree.Owned(owner, spec.Key); found {
		id = stored.ID
	}
	return command.OwnerUpsert{
		Space:       spec.SpaceID,
		Owner:       owner,
		Key:         string(spec.Key),
		ID:          id,
		ExpectedRev: expectedRev,
		Paths:       granted(true),
		Spec: command.OwnerSpec{
			Parent:    parent,
			Path:      spec.Path,
			Style:     spec.Style,
			State:     spec.State,
			ForThread: spec.ForThread,
		},
	}, nil
}

func parentID(
	tree tree.Tree,
	owner domainfolder.Owner,
	key domainfolder.Key,
) (
	id string,
	err error,
) {
	if key == "" {
		return "", nil
	}
	parent, found := tree.Owned(owner, key)
	if !found {
		return "", fmt.Errorf("%w: %s", ErrUnknownParent, key)
	}
	return parent.ID, nil
}

func pathExists(
	path string,
) bool {
	if path == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}
