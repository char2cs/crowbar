package migration

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

type folderParents struct {
	parents spaceParents
	nodes   map[string]tree.Node
	chats   map[string]tree.Placement
}

func newFolderParents(
	parents spaceParents,
	snapshot LegacySnapshot,
	nodes map[string]tree.Node,
) (
	placed folderParents,
) {
	placed = folderParents{parents: parents, nodes: nodes, chats: map[string]tree.Placement{}}
	for id, n := range nodes {
		if n.Kind == tree.KindChat {
			placed.chats[id] = tree.Placement{ParentID: n.ParentID, Order: n.Order}
		}
	}
	for _, t := range snapshot.Trees {
		for id, p := range t.Chats {
			placed.chats[id] = p
		}
	}
	return placed
}

func (p folderParents) of(
	id string,
	space string,
) (
	parent string,
	order int,
) {
	n := p.nodes[id]
	return p.parents.of(n, space), n.Order
}

func (p folderParents) flattened(
	id string,
	space string,
) (
	parent string,
	order int,
) {
	above, order := p.beside(p.nodes[id].ParentID)
	return p.parents.of(tree.Node{ParentID: above}, space), order
}

func (p folderParents) beside(
	chat string,
) (
	parent string,
	order int,
) {
	seen := []string{}
	for !slices.Contains(seen, chat) {
		seen = append(seen, chat)
		if _, nested := p.chats[p.chats[chat].ParentID]; !nested {
			break
		}
		chat = p.chats[chat].ParentID
	}
	place := p.chats[chat]
	return place.ParentID, place.Order + 1
}
