package extension

import (
	"context"
	"fmt"
	"os"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	commandowned "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owned"
	commandowner "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/owner"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/trust"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type Folders struct {
	writer *command.Writer
	look   store.Lookup
}

func NewFolders(
	writer *command.Writer,
	look store.Lookup,
) *Folders {
	return &Folders{writer: writer, look: look}
}

func (e *Folders) List(
	ctx context.Context,
	owner domainextension.ID,
	spaceID string,
) (
	[]domainfolder.Folder,
	error,
) {
	held, err := e.look.FoldersOf(ctx, spaceID)
	if err != nil {
		return nil, fmt.Errorf("folder repository: list folders of %s: %w", owner, err)
	}
	listed := held.OwnedBy(domainfolder.ExtensionOwner(owner))
	for i := range listed {
		listed[i] = commandowned.Seen(held, listed[i])
	}
	return listed, nil
}

func (e *Folders) ByKey(
	ctx context.Context,
	owner domainextension.ID,
	spaceID string,
	key domainfolder.Key,
) (
	domainfolder.Folder,
	bool,
	error,
) {
	held, err := e.look.FoldersOf(ctx, spaceID)
	if err != nil {
		return domainfolder.Folder{}, false, fmt.Errorf("folder repository: folder %s of %s: %w", key, owner, err)
	}
	found, ok := held.Owned(domainfolder.ExtensionOwner(owner), key)
	if !ok {
		return domainfolder.Folder{}, false, nil
	}
	return commandowned.Seen(held, found), true, nil
}

func (e *Folders) ByID(
	ctx context.Context,
	owner domainextension.ID,
	spaceID string,
	id string,
) (
	domainfolder.Folder,
	bool,
	error,
) {
	held, err := e.look.FoldersOf(ctx, spaceID)
	if err != nil {
		return domainfolder.Folder{}, false, fmt.Errorf("folder repository: folder %s of %s: %w", id, owner, err)
	}
	found, ok := held.Folder(id)
	if !ok || found.Owner() != domainfolder.ExtensionOwner(owner) {
		return domainfolder.Folder{}, false, nil
	}
	return commandowned.Seen(held, found), true, nil
}

func (e *Folders) Upsert(
	ctx context.Context,
	owner domainextension.ID,
	spec owned.Spec,
	expectedRev uint64,
) (
	written domainfolder.Folder,
	err error,
) {
	held, err := e.look.OfSpace(ctx, spec.SpaceID)
	if err != nil {
		return domainfolder.Folder{}, fmt.Errorf("folder repository: upsert %s: %w", spec.Key, err)
	}
	cmd, err := upsertCommand(held.Tree, domainfolder.ExtensionOwner(owner), spec, expectedRev)
	if err != nil {
		return domainfolder.Folder{}, fmt.Errorf("folder repository: upsert %s: %w", spec.Key, err)
	}
	tree, err := e.writer.Upsert(ctx, cmd)
	if err != nil {
		return domainfolder.Folder{}, err
	}
	written, _ = tree.Owned(cmd.Owner, spec.Key)
	return commandowned.Seen(tree, written), nil
}

func (e *Folders) Remove(
	ctx context.Context,
	owner domainextension.ID,
	spaceID string,
	key domainfolder.Key,
) error {
	held, err := e.look.OfSpace(ctx, spaceID)
	if err != nil {
		return fmt.Errorf("folder repository: remove %s: %w", key, err)
	}
	extensionOwner := domainfolder.ExtensionOwner(owner)
	stored, _ := held.Tree.Owned(extensionOwner, key)
	_, err = e.writer.Remove(ctx, commandowner.Remove{
		Space:   spaceID,
		Owner:   extensionOwner,
		Key:     string(key),
		Removal: commandowner.Removal{InsidePrepare: true, PathExists: pathExists(stored.Path)},
		Working: trust.Idle(nil),
	})
	return err
}

func upsertCommand(
	tree domaintree.Tree,
	owner domainfolder.Owner,
	spec owned.Spec,
	expectedRev uint64,
) (
	cmd commandowner.Upsert,
	err error,
) {
	parent, err := parentID(tree, owner, spec.Parent)
	if err != nil {
		return commandowner.Upsert{}, err
	}
	id := owned.ReservedID(owner, spec.SpaceID, spec.Key)
	if stored, found := tree.Owned(owner, spec.Key); found {
		id = stored.ID
	}
	return commandowner.Upsert{
		Space:       spec.SpaceID,
		Owner:       owner,
		Key:         string(spec.Key),
		ID:          id,
		ExpectedRev: expectedRev,
		Paths:       trust.Granted(true),
		Spec: commandowner.Spec{
			Parent:    parent,
			Path:      spec.Path,
			Style:     spec.Style,
			State:     spec.State,
			ForThread: spec.ForThread,
		},
	}, nil
}

func parentID(
	tree domaintree.Tree,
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

var ErrUnknownParent = problem.New(problem.InvalidArgument, "folder repository: the parent key names no folder of the owner")
