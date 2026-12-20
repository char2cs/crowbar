//go:build testhooks

package crash

import (
	"context"
	"errors"
	"sync"
)

var errCrashUnbound = errors.New("extension host is not running")

func New() Runner {
	return &port{}
}

type port struct {
	guard sync.Mutex
	run   func(ctx context.Context, id string) error
}

func (p *port) Bind(
	run func(ctx context.Context, id string) error,
) {
	p.guard.Lock()
	defer p.guard.Unlock()
	p.run = run
}

func (p *port) Crash(
	ctx context.Context,
	id string,
) error {
	p.guard.Lock()
	run := p.run
	p.guard.Unlock()
	if run == nil {
		return errCrashUnbound
	}
	return run(ctx, id)
}
