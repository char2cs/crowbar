package budget

import (
	"slices"
	"time"
)

const percentScale = 100

type Samples []time.Duration

func (s Samples) Percentile(
	percent int,
) (
	value time.Duration,
	found bool,
) {
	if len(s) == 0 {
		return 0, false
	}
	ordered := slices.Sorted(slices.Values(s))
	rank := (percent*len(ordered) + percentScale - 1) / percentScale
	return ordered[max(rank, 1)-1], true
}
