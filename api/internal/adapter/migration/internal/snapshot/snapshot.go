package snapshot

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	rowpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/row"
)

type Snapshot struct {
	Home  Home
	Trees []node.Tree
	Rows  []rowpkg.Row
	Tally map[string]map[rowpkg.Fate]int
}

func (s Snapshot) ClassCounts() (
	counts map[rowpkg.Class]int,
) {
	counts = map[rowpkg.Class]int{}
	for _, row := range s.Rows {
		counts[row.Class]++
	}
	return counts
}

func (s Snapshot) FateCounts() (
	counts map[rowpkg.Fate]int,
) {
	counts = map[rowpkg.Fate]int{}
	for _, row := range s.Rows {
		counts[row.Fate]++
	}
	return counts
}
