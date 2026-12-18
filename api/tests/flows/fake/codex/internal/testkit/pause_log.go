package testkit

import (
	"context"
	"sync"
)

type PauseLog struct {
	mu     sync.Mutex
	values []int
}

func (p *PauseLog) Pace(
	ctx context.Context,
	ms int,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.values = append(p.values, ms)
	return nil
}

func (p *PauseLog) Recorded() []int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]int(nil), p.values...)
}
