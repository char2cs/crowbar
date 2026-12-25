package provisioning

import (
	"context"
	"sync"
)

type Background struct {
	quit    chan struct{}
	once    sync.Once
	running sync.WaitGroup
}

func NewBackground() *Background {
	return &Background{quit: make(chan struct{})}
}

func (b *Background) Run(
	request context.Context,
	work func(
		ctx context.Context,
	),
) {
	ctx, cancel := context.WithCancel(context.WithoutCancel(request))
	select {
	case <-b.quit:
		cancel()
	default:
	}
	go b.relay(ctx, cancel)
	b.running.Go(func() {
		defer cancel()
		work(ctx)
	})
}

func (b *Background) relay(
	ctx context.Context,
	cancel context.CancelFunc,
) {
	select {
	case <-b.quit:
		cancel()
	case <-ctx.Done():
	}
}

func (b *Background) Cancel() {
	b.once.Do(func() { close(b.quit) })
}

func (b *Background) Wait(
	ctx context.Context,
) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		b.running.Wait()
	}()
	select {
	case <-done:
	case <-ctx.Done():
	}
}
