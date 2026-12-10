package containment

import (
	"slices"
	"time"
)

const (
	latencyWindow  = 256
	latencyMedian  = 50
	latencyTail    = 95
	percentileBase = 100
)

type latencyRing struct {
	durations [latencyWindow]time.Duration
	next      int
	size      int
}

func (r *latencyRing) record(
	elapsed time.Duration,
) {
	r.durations[r.next] = elapsed
	r.next = (r.next + 1) % latencyWindow
	r.size = min(r.size+1, latencyWindow)
}

func (r *latencyRing) percentiles() (
	p50 time.Duration,
	p95 time.Duration,
) {
	if r.size == 0 {
		return 0, 0
	}
	sorted := slices.Clone(r.durations[:r.size])
	slices.Sort(sorted)
	return rank(sorted, latencyMedian), rank(sorted, latencyTail)
}

func rank(
	sorted []time.Duration,
	percentile int,
) (
	value time.Duration,
) {
	position := (percentile*len(sorted) + percentileBase - 1) / percentileBase
	return sorted[position-1]
}
