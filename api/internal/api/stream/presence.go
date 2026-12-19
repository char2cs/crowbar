package stream

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

type Presence struct {
	holder  PresenceHolder
	emitter PresenceEmitter
	sink    PresenceSink

	mu     sync.Mutex
	counts map[Scope]int
}

func NewPresence(
	holder PresenceHolder,
	emitter PresenceEmitter,
	sink PresenceSink,
) *Presence {
	return &Presence{holder: holder, emitter: emitter, sink: sink, counts: map[Scope]int{}}
}

func (p *Presence) Join(
	ctx context.Context,
	scope Scope,
) (
	err error,
) {
	if err := p.holder.Hold(ctx, scope); err != nil {
		return fmt.Errorf("stream: join %s: %w", scope, err)
	}
	if err := p.enter(ctx, scope); err != nil {
		p.holder.Release(context.WithoutCancel(ctx), scope)
		return err
	}
	return nil
}

func (p *Presence) Leave(
	ctx context.Context,
	scope Scope,
) {
	if !p.exit(ctx, scope) {
		return
	}
	p.holder.Release(context.WithoutCancel(ctx), scope)
}

func (p *Presence) enter(
	ctx context.Context,
	scope Scope,
) (
	err error,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	count := p.counts[scope] + 1
	if count == 1 {
		if err := p.opened(ctx, scope); err != nil {
			return err
		}
	}
	p.counts[scope] = count
	p.announce(scope, count)
	return nil
}

func (p *Presence) exit(
	ctx context.Context,
	scope Scope,
) (
	joined bool,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	count, joined := p.counts[scope]
	if !joined {
		return false
	}
	count--
	p.counts[scope] = count
	if count == 0 {
		delete(p.counts, scope)
		p.closed(context.WithoutCancel(ctx), scope)
	}
	p.announce(scope, count)
	return true
}

func (p *Presence) Rows() (
	rows []wire.Frame,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for scope, count := range p.counts {
		if scope.Kind == ScopeChat {
			rows = append(rows, presenceFrame(scope.Key, count))
		}
	}
	slices.SortFunc(rows, byFrameID)
	return rows
}

func (p *Presence) opened(
	ctx context.Context,
	scope Scope,
) (
	err error,
) {
	if scope.Kind != ScopeSpace {
		return nil
	}
	fact := event.Fact{ID: uuid.NewString(), Name: event.SpaceOpened, Target: scope.Key, Space: scope.Key}
	if err := p.emitter.Append(ctx, fact); err != nil {
		return fmt.Errorf("stream: space %s opened: %w", scope.Key, err)
	}
	return nil
}

func (p *Presence) closed(
	ctx context.Context,
	scope Scope,
) {
	if scope.Kind != ScopeSpace {
		return
	}
	fact := event.Fact{ID: uuid.NewString(), Name: event.SpaceClosed, Target: scope.Key, Space: scope.Key}
	if err := p.emitter.Append(ctx, fact); err != nil {
		slog.WarnContext(ctx, "stream: space closed", "space", scope.Key, "err", err)
	}
}

func (p *Presence) announce(
	scope Scope,
	count int,
) {
	if scope.Kind != ScopeChat {
		return
	}
	p.sink.Publish(presenceFrame(scope.Key, count))
}

func presenceFrame(
	threadID string,
	viewers int,
) (
	frame wire.Frame,
) {
	frame = wire.Frame{
		T:     wire.FrameEntity,
		Scope: string(ScopeSpaces),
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
