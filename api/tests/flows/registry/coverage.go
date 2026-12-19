package registry

import (
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/registry/entry"
	"github.com/char2cs/crowbar/api/tests/flows/registry/result"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func Coverage(
	flows Registry,
	found Scenarios,
	held Quarantine,
	results []result.Result,
) (report Report) {
	passing := passingKeys(results)
	report = Report{
		Areas:        map[string]result.Tally{},
		Destinations: map[entry.Destination]result.Tally{},
	}
	for _, entry := range flows.Live() {
		if isCovered(entry.ID, found, held, passing) {
			report.count(entry, result.Tally.Counted)
			continue
		}
		report.count(entry, result.Tally.Missed)
	}
	return report
}

func (r *Report) count(
	entry entry.Entry,
	outcome func(result.Tally) result.Tally,
) {
	r.Overall = outcome(r.Overall)
	r.Areas[entry.Area] = outcome(r.Areas[entry.Area])
	r.Destinations[entry.Destination] = outcome(r.Destinations[entry.Destination])
}

func passingKeys(results []result.Result) (passing map[result.Key]struct{}) {
	passing = make(map[result.Key]struct{}, len(results))
	for _, outcome := range results {
		key := result.Key{Id: outcome.ID, Platform: outcome.Platform, Surface: outcome.Surface, Variant: outcome.Variant}
		if outcome.Passed {
			passing[key] = struct{}{}
			continue
		}
		delete(passing, key)
	}
	return passing
}

func isCovered(
	id kind.ID,
	found Scenarios,
	held Quarantine,
	passing map[result.Key]struct{},
) bool {
	declared, present := found[id]
	if !present || held.Contains(id) {
		return false
	}
	failing := slices.IndexFunc(expectedKeys(declared), func(key result.Key) bool {
		_, ok := passing[key]
		return !ok
	})
	return failing < 0
}

func expectedKeys(declared scenario.Scenario) (keys []result.Key) {
	variants := slices.Clone(declared.Variants)
	if !slices.Contains(variants, condition.VariantSteady) {
		variants = append(variants, condition.VariantSteady)
	}
	for _, platform := range result.Platforms() {
		for _, surface := range declared.Surfaces {
			keys = appendVariantKeys(keys, declared.ID, platform, surface, variants)
		}
	}
	return keys
}

func appendVariantKeys(
	keys []result.Key,
	id kind.ID,
	platform result.Platform,
	surface kind.Surface,
	variants []condition.Variant,
) []result.Key {
	for _, variant := range variants {
		if variant == condition.VariantShellRestart && surface != kind.SurfaceShell {
			continue
		}
		keys = append(keys, result.Key{Id: id, Platform: platform, Surface: surface, Variant: variant})
	}
	return keys
}
