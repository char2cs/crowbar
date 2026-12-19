package matrix

import (
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/registry/entry"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

var ErrNotApplicable = errors.New("variant: declared variant does not apply to the flow")

func Expand(
	entry entry.Entry,
	declared scenario.Scenario,
) (
	cases []verdict.Case,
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
	surface kind.Surface,
) (
	cases []verdict.Case,
) {
	cases = []verdict.Case{{ID: declared.ID, Surface: surface, Variant: condition.VariantSteady}}
	for _, variant := range slices.Compact(slices.Clone(declared.Variants)) {
		restartsElsewhere := variant == condition.VariantShellRestart && surface != kind.SurfaceShell
		if variant == condition.VariantSteady || restartsElsewhere {
			continue
		}
		cases = append(cases, verdict.Case{ID: declared.ID, Surface: surface, Variant: variant})
	}
	return cases
}
