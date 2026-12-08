package registry

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

var (
	ErrMissingScenario = errors.New("registry: id has no scenario")
	ErrUnknownScenario = errors.New("registry: scenario names an unknown id")
	ErrRetiredScenario = errors.New("registry: retired id has a scenario")
)

func (r Registry) Check(found Scenarios) error {
	return r.check(found, true)
}

func (r Registry) CheckPresent(found Scenarios) error {
	return r.check(found, false)
}

func (r Registry) check(
	found Scenarios,
	requireAll bool,
) error {
	var failures []error
	for _, entry := range r.Flows {
		failures = append(failures, checkEntry(entry, found, requireAll))
	}
	for _, id := range slices.Sorted(maps.Keys(found)) {
		if _, known := r.Find(id); !known {
			failures = append(failures, fmt.Errorf("check registry: %s: %w", id, ErrUnknownScenario))
		}
	}
	return errors.Join(failures...)
}

func checkEntry(
	entry Entry,
	found Scenarios,
	requireAll bool,
) error {
	_, present := found[entry.ID]
	retired := entry.Destination.IsRetired()
	if requireAll && !retired && !present {
		return fmt.Errorf("check registry: %s: %w", entry.ID, ErrMissingScenario)
	}
	if retired && present {
		return fmt.Errorf("check registry: %s: %w", entry.ID, ErrRetiredScenario)
	}
	return nil
}
