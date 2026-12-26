package follow

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/backend"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

const arrivalsBuffer = 1

type arrivals struct {
	dir     string
	backend stream.Backend
	signals chan struct{}
}

func Arrivals(
	ctx context.Context,
	dir string,
) (
	signals <-chan struct{},
	err error,
) {
	followed, err := backend.New(ctx, stream.Spec{Tree: dir, Skip: func(nested string) bool { return nested != dir }})
	if err != nil {
		return nil, fmt.Errorf("watch: arrivals in %s: %w", dir, err)
	}
	a := &arrivals{dir: dir, backend: followed, signals: make(chan struct{}, arrivalsBuffer)}
	go a.relay(ctx)
	return a.signals, nil
}

func (a *arrivals) relay(
	ctx context.Context,
) {
	defer close(a.signals)
	defer safego.Recover("fs.watch.arrivals")
	defer a.close(ctx)
	for a.step(ctx) {
		continue
	}
}

func (a *arrivals) step(
	ctx context.Context,
) bool {
	select {
	case <-ctx.Done():
		return false
	case event, open := <-a.backend.Events():
		a.signal(event)
		return open
	case failure, open := <-a.backend.Errors():
		a.warn(ctx, failure)
		return open
	}
}

func (a *arrivals) signal(
	event stream.Event,
) {
	if event.Op&stream.OpCreate == 0 {
		return
	}
	select {
	case a.signals <- struct{}{}:
	default:
	}
}

func (a *arrivals) warn(
	ctx context.Context,
	failure error,
) {
	if failure != nil {
		slog.WarnContext(ctx, "watch: arrivals", "dir", a.dir, "err", failure)
	}
}

func (a *arrivals) close(
	ctx context.Context,
) {
	if err := a.backend.Close(); err != nil {
		slog.WarnContext(ctx, "watch: close arrivals", "dir", a.dir, "err", err)
	}
}
