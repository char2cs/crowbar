package choice

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

const (
	pullRequestDeadline = 12 * time.Minute
	nightlyDeadline     = 40 * time.Minute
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

func defaultSmoke() []kind.ID {
	return []kind.ID{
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

func (m Mode) Deadline() time.Duration {
	if m == ModeNightly {
		return nightlyDeadline
	}
	return pullRequestDeadline
}

func (m Mode) Admits(
	candidate verdict.Case,
	smoke []kind.ID,
) bool {
	if m == ModeNightly {
		return true
	}
	if candidate.Variant != condition.VariantSteady {
		return false
	}
	headless := candidate.Surface == kind.SurfaceAPI || candidate.Surface == kind.SurfaceCLI
	return headless || slices.Contains(smoke, candidate.ID)
}

func Select(
	cases []verdict.Case,
	mode Mode,
	smoke []kind.ID,
) []verdict.Case {
	return slices.DeleteFunc(slices.Clone(cases), func(candidate verdict.Case) bool {
		return !mode.Admits(candidate, smoke)
	})
}
