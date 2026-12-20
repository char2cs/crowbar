package planrule

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
)

const (
	cycleRule    = 20
	cycleMessage = "import cycle %s"
)

func cycleFindings(
	file string,
	loaded plan,
) (findings []finding.Finding) {
	var cycles [][]string
	for _, start := range slices.Sorted(maps.Keys(loaded.Imports)) {
		cycles = append(cycles, cyclesFrom(loaded.Imports, start, []string{start})...)
	}
	for _, cycle := range distinct(cycles) {
		message := fmt.Sprintf(cycleMessage, strings.Join(cycle, " -> "))
		findings = append(findings, finding.Finding{Path: file, Line: firstLine, Rule: cycleRule, Message: message})
	}
	return findings
}

func distinct(cycles [][]string) (kept [][]string) {
	var keys []string
	for _, cycle := range cycles {
		key := canonical(cycle)
		if !slices.Contains(keys, key) {
			keys = append(keys, key)
			kept = append(kept, cycle)
		}
	}
	return kept
}

func cyclesFrom(
	imports map[string][]string,
	start string,
	trail []string,
) (cycles [][]string) {
	for _, next := range imports[trail[len(trail)-1]] {
		switch {
		case next == start:
			cycles = append(cycles, append(slices.Clone(trail), start))
		case !slices.Contains(trail, next):
			cycles = append(cycles, cyclesFrom(imports, start, append(slices.Clone(trail), next))...)
		}
	}
	return cycles
}

func canonical(cycle []string) string {
	members := slices.Clone(cycle[:len(cycle)-1])
	slices.Sort(members)
	return strings.Join(members, ",")
}
