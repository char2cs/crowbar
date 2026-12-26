package event

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const MaxCausationDepth = 4

type Causation struct {
	links []string
}

func (c Causation) Append(
	link string,
) (
	Causation,
	error,
) {
	if len(c.links) >= MaxCausationDepth {
		return Causation{}, problem.New(
			problem.Conflict,
			fmt.Sprintf("causation chain is already %d deep", MaxCausationDepth),
		)
	}
	return Causation{links: append(slices.Clone(c.links), link)}, nil
}

func (c Causation) Depth() int { return len(c.links) }

func (c Causation) Links() []string { return slices.Clone(c.links) }
