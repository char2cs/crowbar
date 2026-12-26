package presence

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence/refcount"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type Registry struct {
	holder  *refcount.Holder
	emitter Emitter
	sink    Sink

	mu     sync.Mutex
	counts map[subscription.Scope]int
}

func New(
	holder *refcount.Holder,
	emitter Emitter,
	sink Sink,
) *Registry {
	return &Registry{holder: holder, emitter: emitter, sink: sink, counts: map[subscription.Scope]int{}}
}

func (p *Registry) Join(
	ctx context.Context,
	at subscription.Scope,
) (
	err error,
) {
	if err := p.holder.Hold(ctx, at); err != nil {
		return fmt.Errorf("stream: join %s: %w", at, err)
	}
	if err := p.enter(ctx, at); err != nil {
		p.holder.Release(context.WithoutCancel(ctx), at)
		return err
	}
	return nil
}

func (p *Registry) Leave(
	ctx context.Context,
	at subscription.Scope,
) {
	if !p.exit(ctx, at) {
		return
	}
	p.holder.Release(context.WithoutCancel(ctx), at)
}

func (p *Registry) enter(
	ctx context.Context,
	at subscription.Scope,
) (
	err error,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	count := p.counts[at] + 1
	if count == 1 {
		if err := p.opened(ctx, at); err != nil {
			return err
		}
	}
	p.counts[at] = count
	p.announce(at, count)
	return nil
}

func (p *Registry) exit(
	ctx context.Context,
	at subscription.Scope,
) (
	joined bool,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	count, joined := p.counts[at]
	if !joined {
		return false
	}
	count--
	p.counts[at] = count
	if count == 0 {
		delete(p.counts, at)
		p.closed(context.WithoutCancel(ctx), at)
	}
	p.announce(at, count)
	return true
}

func (p *Registry) Rows() (
	rows []wire.Frame,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for at, count := range p.counts {
		if at.Kind == subscription.Chat {
			rows = append(rows, presenceFrame(at.Key, count))
		}
	}
	slices.SortFunc(rows, byFrameID)
	return rows
}

func (p *Registry) opened(
	ctx context.Context,
	at subscription.Scope,
) (
	err error,
) {
	if at.Kind != subscription.Space {
		return nil
	}
	fact := event.Fact{ID: uuid.NewString(), Name: event.SpaceOpened, Target: at.Key, Space: at.Key}
	if err := p.emitter.Append(ctx, fact); err != nil {
		return fmt.Errorf("stream: space %s opened: %w", at.Key, err)
	}
	return nil
}

func (p *Registry) closed(
	ctx context.Context,
	at subscription.Scope,
) {
	if at.Kind != subscription.Space {
		return
	}
	fact := event.Fact{ID: uuid.NewString(), Name: event.SpaceClosed, Target: at.Key, Space: at.Key}
	if err := p.emitter.Append(ctx, fact); err != nil {
		slog.WarnContext(ctx, "stream: space closed", "space", at.Key, "err", err)
	}
}

func (p *Registry) announce(
	at subscription.Scope,
	count int,
) {
	if at.Kind != subscription.Chat {
		return
	}
	p.sink.Publish(presenceFrame(at.Key, count))
}

func presenceFrame(
	threadID string,
	viewers int,
) (
	frame wire.Frame,
) {
	frame = wire.Frame{
		T:     wire.FrameEntity,
		Scope: string(subscription.Spaces),
		Kind:  string(wire.KindPresence),
		ID:    threadID,
	}
	if viewers == 0 {
		frame.Gone = true
		return frame
	}
	frame.Data = fmt.Appendf(nil, `{"viewers":%d}`, viewers)
	return frame
}

func byFrameID(
	a wire.Frame,
	b wire.Frame,
) (
	order int,
) {
	return cmp.Compare(a.ID, b.ID)
}
