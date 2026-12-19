package mcp

import (
	"context"
	"fmt"
	"slices"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type coreScope struct {
	tree    tree.Tree
	caller  DispatchCaller
	visible []domainfolder.Folder
}

func newCoreScope(
	tree tree.Tree,
	caller DispatchCaller,
) coreScope {
	children := map[string][]domainfolder.Folder{}
	for _, held := range tree.Folders() {
		children[held.Parent] = append(children[held.Parent], held)
	}
	visible := []domainfolder.Folder{caller.Folder}
	for next := 0; next < len(visible); next++ {
		visible = append(visible, children[visible[next].ID]...)
	}
	return coreScope{tree: tree, caller: caller, visible: visible}
}

func (s coreScope) sees(
	folderID string,
) bool {
	return slices.ContainsFunc(s.visible, func(held domainfolder.Folder) bool {
		return held.ID == folderID
	})
}

func (s coreScope) hangsBelowCaller(
	chatID string,
) bool {
	seen := map[thread.ID]bool{}
	current := thread.ID(chatID)
	for !seen[current] {
		seen[current] = true
		placement, placed := s.tree.Placement(current)
		if !placed || placement.ParentThread == "" {
			return false
		}
		if placement.ParentThread.String() == s.caller.ThreadID {
			return true
		}
		current = placement.ParentThread
	}
	return false
}

func (c *Core) scopeOf(
	ctx context.Context,
	caller DispatchCaller,
) (
	coreScope,
	error,
) {
	snapshot, err := c.folders.Tree(ctx, caller.SpaceID)
	if err != nil {
		return coreScope{}, fmt.Errorf("mcp: folders of space %s: %w", caller.SpaceID, err)
	}
	return newCoreScope(snapshot.Tree, caller), nil
}
