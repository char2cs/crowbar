package provisioning

import (
	"context"
	"sync"
)

type Background struct {
	track   func() (done func())
	quit    chan struct{}
	once    sync.Once
	running sync.WaitGroup
}

func NewBackground(
	track func() (done func()),
) *Background {
	return &Background{track: track, quit: make(chan struct{})}
}

func (b *Background) Run(
	request context.Context,
	work func(
		ctx context.Context,
	),
) {
	done := b.track()
	b.Serve(request, func(ctx context.Context) {
		defer done()
		work(ctx)
	})
}

func (b *Background) Serve(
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

func (b *Background) Finish(
	request context.Context,
	work func(
		ctx context.Context,
	) error,
) error {
	if err := request.Err(); err != nil {
		return err
	}
	ended := make(chan error, 1)
	b.Serve(request, func(ctx context.Context) {
		if err := ctx.Err(); err != nil {
			ended <- err
			return
		}
		ended <- work(ctx)
	})
	select {
	case err := <-ended:
		return err
	case <-request.Done():
		return request.Err()
	}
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
