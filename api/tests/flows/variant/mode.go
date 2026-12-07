package variant

import (
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

var ErrUnknownMode = errors.New("variant: unknown run mode")

type Mode string

const (
	ModePullRequest Mode = "pr"
	ModeNightly     Mode = "nightly"
)

func ParseMode(
	text string,
) (
	mode Mode,
	err error,
) {
	mode = Mode(text)
	if mode == ModePullRequest || mode == ModeNightly {
		return mode, nil
	}
	return "", fmt.Errorf("parse mode: %q: %w", text, ErrUnknownMode)
}

func smokeFlows() []scenario.ID {
	return []scenario.ID{
		"UF-ONB-01",
		"UF-SPC-01",
		"UF-SPC-02",
		"UF-THR-01",
		"UF-THR-03",
		"UF-THR-06",
		"UF-THR-25",
		"UF-GIT-05",
		"UF-TRE-04",
		"UF-TRE-06",
	}
}

func (m Mode) Admits(
	candidate Case,
) bool {
	if m == ModeNightly {
		return true
	}
	if candidate.Variant != scenario.VariantSteady {
		return false
	}
	headless := candidate.Surface == scenario.SurfaceAPI || candidate.Surface == scenario.SurfaceCLI
	return headless || slices.Contains(smokeFlows(), candidate.ID)
}

func Select(
	cases []Case,
	mode Mode,
) []Case {
	return slices.DeleteFunc(slices.Clone(cases), func(candidate Case) bool {
		return !mode.Admits(candidate)
	})
}
