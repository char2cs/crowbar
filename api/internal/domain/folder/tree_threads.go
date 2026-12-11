package folder

import "github.com/char2cs/crowbar/api/internal/domain"

func (t Tree) ThreadSubtree(
	id domain.ThreadID,
) (
	members []domain.ThreadID,
) {
	members = []domain.ThreadID{id}
	for _, row := range t.descendants(id.String()) {
		if row.Kind == RowThread {
			members = append(members, domain.ThreadID(row.ID))
		}
	}
	return members
}

func (t Tree) ThreadAncestors(
	id domain.ThreadID,
) (
	ancestors []domain.ThreadID,
) {
	seen := map[domain.ThreadID]bool{id: true}
	for at := id; ; {
		parent := t.threads[at].ParentThread
		if parent == "" || seen[parent] {
			return ancestors
		}
		seen[parent] = true
		ancestors = append(ancestors, parent)
		at = parent
	}
}

func (t Tree) PathOf(
	id string,
) string {
	seen := map[string]bool{}
	for at := id; at != "" && !seen[at]; {
		seen[at] = true
		stored, found := t.folders[at]
		if !found {
			return ""
		}
		if stored.Path != "" {
			return stored.Path
		}
		at = stored.Parent
	}
	return ""
}
