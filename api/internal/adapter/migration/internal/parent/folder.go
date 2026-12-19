package parent

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	snapshotpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
)

type Folder struct {
	Parents Space
	nodes   map[string]node.Node
	Chats   map[string]node.Placement
}

func NewFolder(
	parents Space,
	snapshot snapshotpkg.Snapshot,
	nodes map[string]node.Node,
) (
	placed Folder,
) {
	placed = Folder{Parents: parents, nodes: nodes, Chats: map[string]node.Placement{}}
	for id, n := range nodes {
		if n.Kind == node.KindChat {
			placed.Chats[id] = node.Placement{ParentID: n.ParentID, Order: n.Order}
		}
	}
	for _, t := range snapshot.Trees {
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
	return p.Parents.Of(node.Node{ParentID: above}, space), order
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
