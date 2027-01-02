package graph

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
)

func (g Graph) Children(
	parent string,
) []row.Row {
	return slices.Clone(g.levels[g.Row(parent)])
}

func (g Graph) Below(
	id string,
) []row.Row {
	return below(g.levels, g.Row(id), map[string]struct{}{g.Row(id): {}})
}

func below(
	levels map[string][]row.Row,
	parent string,
	seen map[string]struct{},
) (
	rows []row.Row,
) {
	for _, child := range levels[parent] {
		if _, visited := seen[child.ID]; visited {
			continue
		}
		seen[child.ID] = struct{}{}
		rows = append(rows, child)
		rows = append(rows, below(levels, child.ID, seen)...)
	}
	return rows
}

func (g Graph) fillLevels() {
	for id, stored := range g.folders {
		parent := g.Parent(id)
		g.levels[parent] = append(g.levels[parent], row.Row{Kind: row.Folder, ID: id, Order: stored.Order})
	}
	for id, placed := range g.threads {
		if _, housed := g.homes[id]; housed {
			continue
		}
		parent := g.Parent(id.String())
		g.levels[parent] = append(g.levels[parent], row.Row{Kind: row.Thread, ID: id.String(), Order: placed.Order})
	}
	for _, level := range g.levels {
		slices.SortFunc(level, compareRows)
	}
}

func compareRows(
	a row.Row,
	b row.Row,
) int {
	return cmp.Or(cmp.Compare(a.Order, b.Order), cmp.Compare(a.ID, b.ID))
}
