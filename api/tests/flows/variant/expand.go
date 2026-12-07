package variant

import (
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/registry"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

var ErrNotApplicable = errors.New("variant: declared variant does not apply to the flow")

func Expand(
	entry registry.Entry,
	declared scenario.Scenario,
) (
	cases []Case,
	err error,
) {
	for _, variant := range declared.Variants {
		if !applies(variant, entry, declared) {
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
	surface scenario.Surface,
) (
	cases []Case,
) {
	cases = []Case{{ID: declared.ID, Surface: surface, Variant: scenario.VariantSteady}}
	for _, variant := range slices.Compact(slices.Clone(declared.Variants)) {
		restartsElsewhere := variant == scenario.VariantShellRestart && surface != scenario.SurfaceShell
		if variant == scenario.VariantSteady || restartsElsewhere {
			continue
		}
		cases = append(cases, Case{ID: declared.ID, Surface: surface, Variant: variant})
	}
	return cases
}
