package containment

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func (c *Containment) Latency(
	id extension.ID,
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
	id extension.ID,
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
