package registry

import (
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func Coverage(
	flows Registry,
	found Scenarios,
	held Quarantine,
	results []Result,
) (report Report) {
	passing := passingKeys(results)
	report = Report{
		Areas:        map[string]Tally{},
		Destinations: map[Destination]Tally{},
	}
	for _, entry := range flows.Live() {
		if isCovered(entry.ID, found, held, passing) {
			report.count(entry, Tally.Counted)
			continue
		}
		report.count(entry, Tally.Missed)
	}
	return report
}

func (r *Report) count(
	entry Entry,
	outcome func(Tally) Tally,
) {
	r.Overall = outcome(r.Overall)
	r.Areas[entry.Area] = outcome(r.Areas[entry.Area])
	r.Destinations[entry.Destination] = outcome(r.Destinations[entry.Destination])
}

func passingKeys(results []Result) (passing map[resultKey]struct{}) {
	passing = make(map[resultKey]struct{}, len(results))
	for _, result := range results {
		key := resultKey{id: result.ID, platform: result.Platform, surface: result.Surface, variant: result.Variant}
		if result.Passed {
			passing[key] = struct{}{}
			continue
		}
		delete(passing, key)
	}
	return passing
}

func isCovered(
	id scenario.ID,
	found Scenarios,
	held Quarantine,
	passing map[resultKey]struct{},
) bool {
	declared, present := found[id]
	if !present || held.Contains(id) {
		return false
	}
	failing := slices.IndexFunc(expectedKeys(declared), func(key resultKey) bool {
		_, ok := passing[key]
		return !ok
	})
	return failing < 0
}

func expectedKeys(declared scenario.Scenario) (keys []resultKey) {
	variants := slices.Clone(declared.Variants)
	if !slices.Contains(variants, scenario.VariantSteady) {
		variants = append(variants, scenario.VariantSteady)
	}
	for _, platform := range Platforms() {
		for _, surface := range declared.Surfaces {
			keys = appendVariantKeys(keys, declared.ID, platform, surface, variants)
		}
	}
	return keys
}

func appendVariantKeys(
	keys []resultKey,
	id scenario.ID,
	platform Platform,
	surface scenario.Surface,
	variants []scenario.Variant,
) []resultKey {
	for _, variant := range variants {
		if variant == scenario.VariantShellRestart && surface != scenario.SurfaceShell {
			continue
		}
		keys = append(keys, resultKey{id: id, platform: platform, surface: surface, variant: variant})
	}
	return keys
}
