package ask

import (
	"maps"
	"slices"
)

type Change struct {
	Grants    []Permission
	Templates []string
	Tools     []string
}

func (c Change) Empty() bool {
	return len(c.Grants) == 0 && len(c.Templates) == 0 && len(c.Tools) == 0
}

func Diff(
	previous Request,
	next Request,
) Change {
	return Change{
		Grants:    addedGrants(previous, next),
		Templates: changedTemplates(previous, next),
		Tools:     changedTools(previous, next),
	}
}

func addedGrants(
	previous Request,
	next Request,
) (
	added []Permission,
) {
	for _, wanted := range next.Wanted() {
		if !slices.Contains(previous.Capabilities, wanted) {
			added = append(added, wanted)
		}
	}
	return added
}

func changedTemplates(
	previous Request,
	next Request,
) (
	changed []string,
) {
	for _, name := range slices.Sorted(maps.Keys(next.Templates)) {
		before, known := previous.Templates[name]
		if !known || !sameTemplate(before, next.Templates[name]) {
			changed = append(changed, name)
		}
	}
	return changed
}

func changedTools(
	previous Request,
	next Request,
) (
	changed []string,
) {
	for _, tool := range next.Tools {
		index := slices.IndexFunc(previous.Tools, func(before Tool) bool {
			return before.Name == tool.Name
		})
		if index < 0 || previous.Tools[index] != tool {
			changed = append(changed, tool.Name)
		}
	}
	slices.Sort(changed)
	return changed
}

func sameTemplate(
	left Template,
	right Template,
) bool {
	return left.Program == right.Program &&
		sameSet(left.DenyArgs, right.DenyArgs) &&
		sameSet(left.AllowConfig, right.AllowConfig) &&
		sameSet(left.Env, right.Env)
}

func sameSet(
	left []string,
	right []string,
) bool {
	return slices.Equal(unique(left), unique(right))
}
