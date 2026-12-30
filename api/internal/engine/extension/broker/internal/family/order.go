package family

import (
	"cmp"
	"slices"
)

func parentsFirst(
	found []row,
	leader int,
) (
	ordered []row,
) {
	parents := make(map[int]int, len(found))
	for _, each := range found {
		parents[each.pid] = each.parent
	}
	behind := func(
		each row,
	) int {
		if each.pid == leader {
			return 0
		}
		return 1
	}
	ordered = slices.Clone(found)
	slices.SortStableFunc(ordered, func(
		first row,
		second row,
	) int {
		byGeneration := cmp.Compare(generation(parents, first.pid), generation(parents, second.pid))
		return cmp.Or(byGeneration, cmp.Compare(behind(first), behind(second)))
	})
	return ordered
}

func generation(
	parents map[int]int,
	pid int,
) (
	ancestors int,
) {
	for above, listed := parents[pid]; listed && ancestors < len(parents); above, listed = parents[above] {
		ancestors++
	}
	return ancestors
}
