package plan

import (
	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
)

type walk struct {
	children map[string][]tree.Folder
	seen     map[string]bool
	order    []tree.Folder
}

func postOrder(
	members []tree.Folder,
	roots []tree.Folder,
) []tree.Folder {
	w := &walk{children: map[string][]tree.Folder{}, seen: map[string]bool{}}
	for _, member := range members {
		w.children[member.Parent] = append(w.children[member.Parent], member)
	}
	for _, root := range roots {
		w.visit(root)
	}
	return w.order
}

func (w *walk) visit(folder tree.Folder) {
	if w.seen[folder.Key] {
		return
	}
	w.seen[folder.Key] = true
	for _, child := range w.children[folder.Key] {
		w.visit(child)
	}
	w.order = append(w.order, folder)
}
