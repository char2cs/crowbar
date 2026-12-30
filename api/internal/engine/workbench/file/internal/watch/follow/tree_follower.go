package follow

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/owner"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/subtree"
)

type treeFollower struct {
	root    string
	build   Builder
	lookout Builder
	changed func(change filechange.Type)
	seen    chain
	wake    chan struct{}

	mu       sync.Mutex
	cancel   context.CancelFunc
	started  bool
	stopped  bool
	done     chan struct{}
	retiring chan struct{}
	retire   func()
}

func NewTree(
	root string,
	build Builder,
	lookout Builder,
	changed func(change filechange.Type),
) (
	followed Tree,
	err error,
) {
	if _, err := build(root, subtree.Anchor{}); err != nil {
		return nil, fmt.Errorf("watch: follow %s: %w", root, err)
	}
	retiring := make(chan struct{})
	return &treeFollower{
		root:     root,
		build:    build,
		lookout:  lookout,
		changed:  changed,
		seen:     resolve(root),
		wake:     make(chan struct{}, 1),
		done:     make(chan struct{}),
		retiring: retiring,
		retire:   sync.OnceFunc(func() { close(retiring) }),
	}, nil
}

func (f *treeFollower) Start(
	ctx context.Context,
) error {
	loopCtx, err := f.claim(ctx)
	if err != nil {
		return err
	}
	current, err := f.arm(loopCtx, f.build)
	if err != nil {
		f.cancel()
		close(f.done)
		return err
	}
	if !current.chain.same(f.seen) {
		f.report(loopCtx, f.seen, current.chain)
	}
	go f.follow(loopCtx, current)
	return nil
}

func (f *treeFollower) claim(
	ctx context.Context,
) (
	loopCtx context.Context,
	err error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.started {
		return nil, owner.ErrAlreadyStarted
	}
	if f.stopped {
		return nil, context.Canceled
	}
	f.started = true
	loopCtx, f.cancel = context.WithCancel(ctx)
	return loopCtx, nil
}

func (f *treeFollower) Retire() {
	f.halt()
	if !f.running() {
		return
	}
	f.retire()
	<-f.done
}

func (f *treeFollower) Stop() {
	f.halt()
	if !f.running() {
		return
	}
	f.cancel()
	<-f.done
}

func (f *treeFollower) Revive() {
	offer(f.wake)
}

func offer(
	signals chan<- struct{},
) {
	select {
	case signals <- struct{}{}:
	default:
	}
}

func (f *treeFollower) halt() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stopped = true
}

func (f *treeFollower) running() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.started
}

func (f *treeFollower) arm(
	ctx context.Context,
	build Builder,
) (
	current armed,
	err error,
) {
	for settled := false; !settled; {
		current, settled, err = f.attempt(ctx, build)
		if err != nil {
			return armed{}, err
		}
	}
	return current, nil
}

func (f *treeFollower) attempt(
	ctx context.Context,
	build Builder,
) (
	current armed,
	settled bool,
	err error,
) {
	found := resolve(f.root)
	current = armed{chain: found, touched: make(chan struct{}, 1), taken: make(chan struct{}, 1), whole: true}
	current.tree, err = f.watcherOf(found, build, current.anchor())
	if err != nil {
		return armed{}, false, fmt.Errorf("watch: follow %s: %w", f.root, err)
	}
	if err := current.tree.Start(ctx); err != nil {
		return armed{}, false, fmt.Errorf("watch: follow %s: %w", f.root, err)
	}
	if !resolve(f.root).same(found) {
		current.tree.Stop()
		return armed{}, false, nil
	}
	return current, true, nil
}

func (f *treeFollower) watcherOf(
	found chain,
	build Builder,
	anchor subtree.Anchor,
) (
	tree Tree,
	err error,
) {
	if found.present {
		return build(found.at, anchor)
	}
	return f.lookout(found.at, anchor)
}

func (f *treeFollower) follow(
	ctx context.Context,
	current armed,
) {
	defer close(f.done)
	defer safego.Recover("workbench.file.watch.follow")
	for more := true; more; {
		current, more = f.step(ctx, current)
	}
	current.tree.Stop()
}

func (f *treeFollower) step(
	ctx context.Context,
	current armed,
) (
	next armed,
	more bool,
) {
	select {
	case <-ctx.Done():
		return current, false
	case <-f.retiring:
		current.tree.Retire()
		return current, false
	case <-current.taken:
		return f.catchUp(ctx, current), true
	case <-current.touched:
		return f.look(ctx, current), true
	case <-f.wake:
		return f.look(ctx, current), true
	}
}

func (f *treeFollower) look(
	ctx context.Context,
	current armed,
) (
	next armed,
) {
	steady := current.whole && resolve(f.root).same(current.chain)
	if steady {
		return current
	}
	return f.catchUp(ctx, current)
}

func (f *treeFollower) catchUp(
	ctx context.Context,
	current armed,
) (
	next armed,
) {
	current.tree.Stop()
	next, err := f.arm(ctx, f.build)
	if err != nil {
		f.warn(ctx, err)
		next, err = f.arm(ctx, f.lookout)
		next.whole = false
	}
	if err != nil {
		f.warn(ctx, err)
		next = armed{tree: current.tree, chain: resolve(f.root)}
	}
	f.report(ctx, current.chain, next.chain)
	return next
}

func (f *treeFollower) warn(
	ctx context.Context,
	err error,
) {
	if ctx.Err() == nil {
		slog.WarnContext(ctx, "watch: follow again", "root", f.root, "err", err)
	}
}

func (f *treeFollower) report(
	ctx context.Context,
	was chain,
	is chain,
) {
	if ctx.Err() != nil {
		return
	}
	if is.present {
		f.changed(filechange.Created)
		return
	}
	if was.present {
		f.changed(filechange.Deleted)
	}
}
