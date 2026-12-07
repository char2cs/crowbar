package thread

import (
	"context"
	"sync"
)

type LiveBackground struct {
	mu      sync.Mutex
	stopped bool
	cancels map[*context.CancelFunc]struct{}
	wg      sync.WaitGroup
}

func NewLiveBackground() *LiveBackground {
	return &LiveBackground{cancels: map[*context.CancelFunc]struct{}{}}
}

func (b *LiveBackground) Run(
	parent context.Context,
	work func(ctx context.Context),
) {
	ctx, cancel := context.WithCancel(context.WithoutCancel(parent))
	b.mu.Lock()
	if b.stopped {
		cancel()
	}
	b.cancels[&cancel] = struct{}{}
	b.wg.Add(1)
	b.mu.Unlock()
	go func() {
		defer b.wg.Done()
		defer b.forget(&cancel)
		work(ctx)
	}()
}

func (b *LiveBackground) Stop() {
	b.mu.Lock()
	b.stopped = true
	for cancel := range b.cancels {
		(*cancel)()
	}
	b.mu.Unlock()
	b.wg.Wait()
}

func (b *LiveBackground) forget(
	cancel *context.CancelFunc,
) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.cancels, cancel)
	(*cancel)()
}
