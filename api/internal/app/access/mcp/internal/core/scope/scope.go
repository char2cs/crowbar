package scope

import (
	"slices"

	internalcaller "github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	foldertree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Scope interface {
	Sees(
		folderID string,
	) bool
	HangsBelowCaller(
		chatID string,
	) bool
	Placement(
		id thread.ID,
	) (
		placement domainfolder.Placement,
		placed bool,
	)
	Visible() []domainfolder.Folder
	CallerFolder() domainfolder.Folder
}

type scope struct {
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
	return scope{tree: tree, caller: caller, visible: visible}
}

func (s scope) Sees(
	folderID string,
) bool {
	return slices.ContainsFunc(s.visible, func(held domainfolder.Folder) bool {
		return held.ID == folderID
	})
}

func (s scope) HangsBelowCaller(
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

func (s scope) Placement(
	id thread.ID,
) (
	placement domainfolder.Placement,
	placed bool,
) {
	return s.tree.Placement(id)
}

func (s scope) Visible() []domainfolder.Folder {
	return s.visible
}

func (s scope) CallerFolder() domainfolder.Folder {
	return s.caller.Folder
}
