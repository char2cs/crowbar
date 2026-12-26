package follow

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const Task = "stream.follow"

type Follow struct {
	scope subscription.Scope
	name  string
	out   Sink

	mu         sync.Mutex
	synced     bool
	closed     bool
	overflowed bool
}

func New(
	scope subscription.Scope,
	out Sink,
) *Follow {
	return &Follow{scope: scope, name: scope.String(), out: out}
}

func (f *Follow) Run(
	ctx context.Context,
	src Attacher,
	since int64,
) (
	err error,
) {
	attachErr := attachSafely(ctx, src, f.scope.Key, since, func(fr wire.Frame) { f.emit(ctx, fr) })
	select {
	case <-ctx.Done():
		return nil
	default:
		return f.finish(ctx, attachErr)
	}
}

func attachSafely(
	ctx context.Context,
	src Attacher,
	key string,
	since int64,
	emit func(f wire.Frame),
) (
	err error,
) {
	defer safego.RecoverFn(Task, func(recovered any) {
		err = fmt.Errorf("stream: follow panicked: %v", recovered)
	})
	return src.Attach(ctx, key, since, emit)
}

func (f *Follow) emit(
	ctx context.Context,
	fr wire.Frame,
) {
	if !f.isSynced() && !f.out.Await(ctx) {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed || f.overflowed {
		return
	}
	fr.Scope = f.name
	f.closed = fr.T == wire.FrameClosed
	if !f.push(fr) {
		f.overflowed = true
		return
	}
	f.synced = f.synced || fr.T == wire.FrameSynced
}

func (f *Follow) isSynced() (synced bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.synced
}

func (f *Follow) push(
	fr wire.Frame,
) (
	accepted bool,
) {
	if f.synced {
		return f.out.PushLive(fr)
	}
	return f.out.Push(fr)
}

func (f *Follow) finish(
	ctx context.Context,
	attachErr error,
) (
	err error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.overflowed {
		return fmt.Errorf("stream: follow %s: %w", f.name, ErrOverflow)
	}
	if f.closed {
		return nil
	}
	f.closed = true
	if attachErr == nil {
		f.out.Push(wire.Closed(f.name, wire.ReasonResync, nil))
		return nil
	}
	if problem.CodeOf(attachErr) == problem.Internal {
		slog.WarnContext(ctx, "stream: follow", "scope", f.name, "err", attachErr)
	}
	f.out.Push(subscription.Refusal(f.name, attachErr))
	return nil
}
