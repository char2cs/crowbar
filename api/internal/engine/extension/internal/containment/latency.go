package containment

import (
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (c *Containment) Latency(
	id domain.ExtensionID,
) (
	p50 time.Duration,
	p95 time.Duration,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ring, found := c.latencies[id]
	if !found {
		return 0, 0
	}
	return ring.percentiles()
}

func (c *Containment) observe(
	id domain.ExtensionID,
	elapsed time.Duration,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ring, found := c.latencies[id]
	if !found {
		ring = &latencyRing{}
		c.latencies[id] = ring
	}
	ring.record(elapsed)
}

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
