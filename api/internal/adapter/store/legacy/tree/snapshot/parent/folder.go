package parent

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

type Folder struct {
	Parents Space
	nodes   map[string]tree.Node
	Chats   map[string]tree.Placement
}

func NewFolder(
	parents Space,
	snap snapshot.Snapshot,
	nodes map[string]tree.Node,
) (
	placed Folder,
) {
	placed = Folder{Parents: parents, nodes: nodes, Chats: map[string]tree.Placement{}}
	for id, n := range nodes {
		if n.Kind == tree.KindChat {
			placed.Chats[id] = tree.Placement{ParentID: n.ParentID, Order: n.Order}
		}
	}
	for _, t := range snap.Trees {
		for id, p := range t.Chats {
			placed.Chats[id] = p
		}
	}
	return placed
}

func (p Folder) Of(
	id string,
	space string,
) (
	parent string,
	order int,
) {
	n := p.nodes[id]
	return p.Parents.Of(n, space), n.Order
}

func (p Folder) Flattened(
	id string,
	space string,
) (
	parent string,
	order int,
) {
	above, order := p.beside(p.nodes[id].ParentID)
	return p.Parents.Of(tree.Node{ParentID: above}, space), max(order, p.nodes[id].Order)
}

func (p Folder) beside(
	chat string,
) (
	parent string,
	order int,
) {
	seen := []string{}
	for !slices.Contains(seen, chat) {
		seen = append(seen, chat)
		if _, nested := p.Chats[p.Chats[chat].ParentID]; !nested {
			break
		}
		chat = p.Chats[chat].ParentID
	}
	place := p.Chats[chat]
	return place.ParentID, place.Order + 1
}
