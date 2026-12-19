package structure

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func (s *Space) removeOwned(
	ctx context.Context,
	task owned.Task,
) error {
	for _, owner := range s.extensions.Owners() {
		if err := s.removeRoots(ctx, task, owner); err != nil {
			return fmt.Errorf("owner %s: %w", owner.ID, err)
		}
	}
	return nil
}

func (s *Space) removeRoots(
	ctx context.Context,
	task owned.Task,
	owner SpaceOwner,
) error {
	held, err := s.folders.Tree(ctx, task.Operation.Space)
	if err != nil {
		return fmt.Errorf("tree: %w", err)
	}
	roots := ownedRoots(held.Tree, owner.ID)
	if len(roots) == 0 {
		return nil
	}
	if !owner.Enabled {
		return &problem.Error{Code: problem.Unavailable, Message: owner.Name + " is off"}
	}
	if !owner.Removes {
		return nil
	}
	for _, root := range roots {
		if err = s.removeRoot(ctx, task, owner, root); err != nil {
			return fmt.Errorf("remove folder %s: %w", root.ID, err)
		}
	}
	return nil
}

func (s *Space) removeRoot(
	ctx context.Context,
	task owned.Task,
	owner SpaceOwner,
	root domainfolder.Folder,
) error {
	key, err := idempotency.NewKey(string(task.Key) + "/" + root.ID)
	if err != nil {
		return err
	}
	return s.extensions.Remove(ctx, SpaceRemoval{
		Owner:   owner.ID,
		Folder:  root,
		Origin:  task.Operation.Origin,
		Key:     key,
		Consent: task.Consent,
	})
}

func ownedRoots(
	tree tree.Tree,
	owner extension.ID,
) (
	roots []domainfolder.Folder,
) {
	for _, stored := range tree.Folders() {
		if isRootOf(tree, stored, owner) {
			roots = append(roots, stored)
		}
	}
	slices.SortFunc(roots, byID)
	return roots
}

func isRootOf(
	tree tree.Tree,
	stored domainfolder.Folder,
	owner extension.ID,
) bool {
	ownedByOwner := !stored.Owner().IsUser() && ownerOf(stored) == owner
	return ownedByOwner && !underOwned(tree, stored)
}

func byID(
	a domainfolder.Folder,
	b domainfolder.Folder,
) int {
	return strings.Compare(a.ID, b.ID)
}

func underOwned(
	tree tree.Tree,
	stored domainfolder.Folder,
) bool {
	current := stored
	for range len(tree.Folders()) {
		parent, found := tree.Folder(current.Parent)
		if !found {
			return false
		}
		if !parent.Owner().IsUser() {
			return true
		}
		current = parent
	}
	return false
}
