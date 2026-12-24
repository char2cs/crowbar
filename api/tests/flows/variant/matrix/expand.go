package matrix

import (
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/registry/entry"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

var ErrNotApplicable = errors.New("variant: declared variant does not apply to the flow")

func Expand(
	item entry.Entry,
	declared scenario.Scenario,
) (
	cases []verdict.Case,
	err error,
) {
	for _, variant := range declared.Variants {
		if !applies(variant, item, declared) {
			return nil, fmt.Errorf("expand %s: %q: %w", declared.ID, string(variant), ErrNotApplicable)
		}
	}
	for _, surface := range declared.Surfaces {
		cases = append(cases, surfaceCases(declared, surface)...)
	}
	return cases, nil
}

func surfaceCases(
	declared scenario.Scenario,
	surface kind.Surface,
) (
	cases []verdict.Case,
) {
	cases = []verdict.Case{{ID: declared.ID, Surface: surface, Variant: condition.VariantSteady}}
	drivesApp := surface == kind.SurfaceShell || surface == kind.SurfacePane
	appOwned := drivesApp && arrange.AppOwnsEngine(declared.Given)
	for _, variant := range slices.Compact(slices.Clone(declared.Variants)) {
		restartsElsewhere := variant == condition.VariantShellRestart && surface != kind.SurfaceShell
		faultsOwned := appOwned && faultsEngine(variant)
		refused := restartsElsewhere || faultsOwned
		if variant == condition.VariantSteady || refused {
			continue
		}
		cases = append(cases, verdict.Case{ID: declared.ID, Surface: surface, Variant: variant})
	}
	return cases
}

func faultsEngine(
	variant condition.Variant,
) bool {
	_, killed := variant.Kill9Step()
	_, shutDown := variant.ShutdownStep()
	return killed || shutDown || variant == condition.VariantExtCrash
}
