package threadhost

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const threadDepthCapacity = 4096

type Depths interface {
	Depth(
		_ context.Context,
		thread domain.ThreadID,
	) (
		depth int,
	)
	Carry(
		_ context.Context,
		thread domain.ThreadID,
		depth int,
	)
}
type depths struct {
	mu     sync.Mutex
	depths map[domain.ThreadID]int
	order  []domain.ThreadID
}

func NewThreadDepths() *depths {
	return &depths{depths: map[domain.ThreadID]int{}}
}

func (d *depths) Depth(
	_ context.Context,
	thread domain.ThreadID,
) (
	depth int,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.depths[thread]
}

func (d *depths) Carry(
	_ context.Context,
	thread domain.ThreadID,
	depth int,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, known := d.depths[thread]; !known {
		d.admit(thread)
	}
	d.depths[thread] = depth
}

func (d *depths) admit(
	thread domain.ThreadID,
) {
	if len(d.order) >= threadDepthCapacity {
		delete(d.depths, d.order[0])
		d.order = d.order[1:]
	}
	d.order = append(d.order, thread)
}
