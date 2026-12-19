package plan

import "slices"

type Nesting struct {
	Base     map[string]string
	Roster   Roster
	Created  map[string]string
	Fallback string
}

func (n Nesting) ParentOf(branch string) string {
	parent := n.Base[branch]
	if key, found := n.Created[parent]; found {
		return key
	}
	if key, found := n.Roster.ByBranch[parent]; found {
		return key
	}
	return n.Fallback
}

func AncestorsOf(
	branch string,
	defaultBranch string,
	base map[string]string,
	stop func(branch string) bool,
) (ancestors []string) {
	visited := map[string]bool{branch: true}
	for current := base[branch]; current != "" && current != defaultBranch; current = base[current] {
		if stop(current) || visited[current] {
			break
		}
		visited[current] = true
		ancestors = append(ancestors, current)
	}
	slices.Reverse(ancestors)
	return ancestors
}
