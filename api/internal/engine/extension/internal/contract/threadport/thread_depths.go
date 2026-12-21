package threadport

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const threadDepthCapacity = 4096

type ThreadDepths struct {
	mu     sync.Mutex
	depths map[thread.ID]int
	order  []thread.ID
}

func NewThreadDepths() *ThreadDepths {
	return &ThreadDepths{depths: map[thread.ID]int{}}
}

func (d *ThreadDepths) Depth(
	_ context.Context,
	threadID thread.ID,
) (
	depth int,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.depths[threadID]
}

func (d *ThreadDepths) Carry(
	_ context.Context,
	threadID thread.ID,
	depth int,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, known := d.depths[threadID]; !known {
		d.Admit(threadID)
	}
	d.depths[threadID] = depth
}

func (d *ThreadDepths) Admit(
	threadID thread.ID,
) {
	if len(d.order) >= threadDepthCapacity {
		delete(d.depths, d.order[0])
		d.order = d.order[1:]
	}
	d.order = append(d.order, threadID)
}
