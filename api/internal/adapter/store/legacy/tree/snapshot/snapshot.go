package snapshot

import (
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
)

type Snapshot struct {
	Home  Home
	Trees []tree.Tree
	Rows  []Row
	Tally map[string]map[Fate]int
}

func (s Snapshot) ClassCounts() (
	counts map[Class]int,
) {
	counts = map[Class]int{}
	for _, row := range s.Rows {
		counts[row.Class]++
	}
	return counts
}

func (s Snapshot) FateCounts() (
	counts map[Fate]int,
) {
	counts = map[Fate]int{}
	for _, row := range s.Rows {
		counts[row.Fate]++
	}
	return counts
}
