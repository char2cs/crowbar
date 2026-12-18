package flow

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/registry"
	"github.com/char2cs/crowbar/api/tests/flows/registry/result"
	"github.com/char2cs/crowbar/api/tests/flows/variant/choice"
	"github.com/char2cs/crowbar/api/tests/flows/variant/matrix"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
	"github.com/char2cs/crowbar/api/tests/flows/variant/xunit"
)

const (
	registryFile   = "flows.yaml"
	quarantineFile = "quarantine.yaml"
	scenariosDir   = "scenarios"
)

func Plan(
	fsys fs.FS,
	now time.Time,
	settings choice.Settings,
) (
	jobs []verdict.Job,
	err error,
) {
	flows, err := registry.Load(fsys, registryFile)
	if err != nil {
		return nil, err
	}
	held, err := registry.LoadQuarantine(fsys, quarantineFile)
	if err != nil {
		return nil, err
	}
	scenarioFS, err := fs.Sub(fsys, scenariosDir)
	if err != nil {
		return nil, fmt.Errorf("plan: %w", err)
	}
	found, err := registry.LoadScenarios(scenarioFS)
	if err != nil {
		return nil, err
	}
	if err = errors.Join(checkRegistry(flows, found, settings), held.Check(flows, now)); err != nil {
		return nil, fmt.Errorf("plan: registry gate: %w", err)
	}
	jobs, err = expandLive(flows, found, held, settings)
	if err != nil {
		return nil, err
	}
	return verdict.Repeat(jobs, settings.Repeat)
}

func checkRegistry(
	flows registry.Registry,
	found registry.Scenarios,
	settings choice.Settings,
) error {
	if settings.Selecting() {
		return flows.CheckPresent(found)
	}
	return flows.Check(found)
}

func Conclude(
	report io.Writer,
	platform result.Platform,
	outcomes []verdict.Outcome,
) (
	failed []verdict.Outcome,
	err error,
) {
	folded := verdict.Fold(outcomes)
	if err = xunit.WriteJUnit(report, platform, folded); err != nil {
		return nil, fmt.Errorf("conclude: %w", err)
	}
	for _, outcome := range folded {
		if outcome.Status == verdict.StatusFailed {
			failed = append(failed, outcome)
		}
	}
	return failed, nil
}

func expandLive(
	flows registry.Registry,
	found registry.Scenarios,
	held registry.Quarantine,
	settings choice.Settings,
) (
	jobs []verdict.Job,
	err error,
) {
	for _, entry := range flows.Live() {
		declared := found[entry.ID]
		excluded := held.Contains(entry.ID) || !settings.Shard.Owns(entry.ID)
		if excluded || !settings.Selects(declared) {
			continue
		}
		cases, expandErr := matrix.Expand(entry, declared)
		if expandErr != nil {
			return nil, expandErr
		}
		for _, selected := range choice.Select(cases, settings.Mode, settings.Smoke) {
			jobs = append(jobs, verdict.Job{Case: selected, Scenario: declared})
		}
	}
	return jobs, nil
}
