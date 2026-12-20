package containment

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (c *monitor) Latency(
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

func (c *monitor) observe(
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

func rank(
	sorted []time.Duration,
	percentile int,
) (
	value time.Duration,
) {
	position := (percentile*len(sorted) + percentileBase - 1) / percentileBase
	return sorted[position-1]
}
