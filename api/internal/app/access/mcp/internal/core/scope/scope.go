package scope

import (
	"slices"

	internalcaller "github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	foldertree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Scope struct {
	tree    foldertree.Tree
	caller  internalcaller.Caller
	visible []domainfolder.Folder
}

func New(
	tree foldertree.Tree,
	caller internalcaller.Caller,
) Scope {
	children := map[string][]domainfolder.Folder{}
	for _, held := range tree.Folders() {
		children[held.Parent] = append(children[held.Parent], held)
	}
	visible := []domainfolder.Folder{caller.Folder}
	for next := 0; next < len(visible); next++ {
		visible = append(visible, children[visible[next].ID]...)
	}
	return Scope{tree: tree, caller: caller, visible: visible}
}

func (s Scope) Sees(
	folderID string,
) bool {
	return slices.ContainsFunc(s.visible, func(held domainfolder.Folder) bool {
		return held.ID == folderID
	})
}

func (s Scope) Above() []thread.ID {
	return s.tree.ThreadsAbove(s.caller.ThreadID)
}

func (s Scope) HangsBelowCaller(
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

func (s Scope) Placement(
	id thread.ID,
) (
	placement domainfolder.Placement,
	placed bool,
) {
	return s.tree.Placement(id)
}

func (s Scope) Visible() []domainfolder.Folder {
	return s.visible
}

func (s Scope) CallerFolder() domainfolder.Folder {
	return s.caller.Folder
}
