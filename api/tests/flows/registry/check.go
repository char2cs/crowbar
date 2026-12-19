package registry

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/registry/entry"
)

var (
	ErrMissingScenario = errors.New("registry: id has no scenario")
	ErrUnknownScenario = errors.New("registry: scenario names an unknown id")
	ErrRetiredScenario = errors.New("registry: retired id has a scenario")
)

func (r Registry) Check(found Scenarios) error {
	return errors.Join(r.checkComplete(found), r.CheckPresent(found))
}

func (r Registry) CheckPresent(found Scenarios) error {
	var failures []error
	for _, entry := range r.Flows {
		failures = append(failures, checkRetired(entry, found))
	}
	for _, id := range slices.Sorted(maps.Keys(found)) {
		if _, known := r.Find(id); !known {
			failures = append(failures, fmt.Errorf("check registry: %s: %w", id, ErrUnknownScenario))
		}
	}
	return errors.Join(failures...)
}

func (r Registry) checkComplete(found Scenarios) error {
	var failures []error
	for _, entry := range r.Flows {
		if _, present := found[entry.ID]; !present && !entry.Destination.IsRetired() {
			failures = append(failures, fmt.Errorf("check registry: %s: %w", entry.ID, ErrMissingScenario))
		}
	}
	return errors.Join(failures...)
}

func checkRetired(
	entry entry.Entry,
	found Scenarios,
) error {
	_, present := found[entry.ID]
	if entry.Destination.IsRetired() && present {
		return fmt.Errorf("check registry: %s: %w", entry.ID, ErrRetiredScenario)
	}
	return nil
}
