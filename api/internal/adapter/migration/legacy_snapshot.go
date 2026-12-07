package migration

import "github.com/char2cs/crowbar/api/internal/domain/tree"

type LegacySnapshot struct {
	Home  LegacyHome
	Trees []tree.Tree
	Rows  []LegacyRow
	Tally map[string]map[LegacyFate]int
}

func (s LegacySnapshot) ClassCounts() (
	counts map[LegacyClass]int,
) {
	counts = map[LegacyClass]int{}
	for _, row := range s.Rows {
		if row.Class != "" {
			counts[row.Class]++
		}
	}
	return counts
}

func (s LegacySnapshot) FateCounts() (
	counts map[LegacyFate]int,
) {
	counts = map[LegacyFate]int{}
	for _, row := range s.Rows {
		counts[row.Fate]++
	}
	return counts
}
