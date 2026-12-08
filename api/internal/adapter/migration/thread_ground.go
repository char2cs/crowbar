package migration

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

func (p threadPlan) ground(
	id string,
) (
	ground string,
	above []string,
) {
	chats := p.folders.placed.chats
	for seen := map[string]struct{}{}; ; id = above[len(above)-1] {
		seen[id] = struct{}{}
		parent := chats[id].ParentID
		_, nested := chats[parent]
		_, looped := seen[parent]
		if !nested || looped {
			return parent, above
		}
		above = append(above, parent)
	}
}

func (p threadPlan) spaceOf(
	id string,
	project string,
) (
	space string,
) {
	ground, _ := p.ground(id)
	return p.folders.spaces.spaceOf(ground, project)
}

func (p threadPlan) placementOf(
	id string,
	space string,
) (
	placement folder.Placement,
) {
	ground, above := p.ground(id)
	nearest := slices.IndexFunc(above, p.isKept)
	if nearest >= 0 {
		placement.ParentThread = domain.ThreadID(above[nearest])
	}
	placement.Folder = p.folders.placed.parents.of(tree.Node{ParentID: ground}, space)
	placement.Order = p.folders.placed.chats[id].Order
	return placement
}

func (p threadPlan) isKept(
	id string,
) (
	kept bool,
) {
	_, kept = p.kept[id]
	return kept
}

func (p threadPlan) depthOf(
	id string,
) (
	depth int,
) {
	_, above := p.ground(id)
	return len(slices.DeleteFunc(slices.Clone(above), func(ancestor string) bool {
		return !p.isKept(ancestor)
	}))
}
