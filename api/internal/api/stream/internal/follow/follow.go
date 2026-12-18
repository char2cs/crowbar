package follow

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const Task = "stream.follow"

type Follow interface {
	Run(ctx context.Context, src Attacher, since int64) (err error)
}

type follower struct {
	scope scope.Scope
	name  string
	out   Sink

	mu         sync.Mutex
	synced     bool
	closed     bool
	overflowed bool
}

func New(
	scope scope.Scope,
	out Sink,
) Follow {
	return &follower{scope: scope, name: scope.String(), out: out}
}

func (f *follower) Run(
	ctx context.Context,
	src Attacher,
	since int64,
) (
	err error,
) {
	attachErr := attachSafely(ctx, src, f.scope.Key, since, func(fr event.Frame) { f.emit(ctx, fr) })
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
	emit func(f event.Frame),
) (
	err error,
) {
	defer safego.RecoverFn(Task, func(recovered any) {
		err = fmt.Errorf("stream: follow panicked: %v", recovered)
	})
	return src.Attach(ctx, key, since, emit)
}

func (f *follower) emit(
	ctx context.Context,
	fr event.Frame,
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
	f.closed = fr.T == event.FrameClosed
	if !f.push(fr) {
		f.overflowed = true
		return
	}
	f.synced = f.synced || fr.T == event.FrameSynced
}

func (f *follower) isSynced() (synced bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.synced
}

func (f *follower) push(
	fr event.Frame,
) (
	accepted bool,
) {
	if f.synced {
		return f.out.PushLive(fr)
	}
	return f.out.Push(fr)
}

func (f *follower) finish(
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
		f.out.Push(event.Closed(f.name, event.ReasonResync, nil))
		return nil
	}
	if problem.CodeOf(attachErr) == problem.Internal {
		slog.WarnContext(ctx, "stream: follow", "scope", f.name, "err", attachErr)
	}
	f.out.Push(scope.Refusal(f.name, attachErr))
	return nil
}
