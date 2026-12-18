package presence

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/emitter"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type Presence struct {
	holder  PresenceHolder
	emitter emitter.PresenceEmitter
	sink    PresenceSink

	mu     sync.Mutex
	counts map[scope.Scope]int
}

func NewPresence(
	holder PresenceHolder,
	emitter emitter.PresenceEmitter,
	sink PresenceSink,
) *Presence {
	return &Presence{holder: holder, emitter: emitter, sink: sink, counts: map[scope.Scope]int{}}
}

func (p *Presence) Join(
	ctx context.Context,
	at scope.Scope,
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

func (p *Presence) Leave(
	ctx context.Context,
	at scope.Scope,
) {
	if !p.exit(ctx, at) {
		return
	}
	p.holder.Release(context.WithoutCancel(ctx), at)
}

func (p *Presence) enter(
	ctx context.Context,
	at scope.Scope,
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

func (p *Presence) exit(
	ctx context.Context,
	at scope.Scope,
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

func (p *Presence) Rows() (
	rows []event.Frame,
) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for at, count := range p.counts {
		if at.Kind == scope.ScopeChat {
			rows = append(rows, presenceFrame(at.Key, count))
		}
	}
	slices.SortFunc(rows, byFrameID)
	return rows
}

func (p *Presence) opened(
	ctx context.Context,
	at scope.Scope,
) (
	err error,
) {
	if at.Kind != scope.ScopeSpace {
		return nil
	}
	fact := event.Fact{ID: uuid.NewString(), Name: event.SpaceOpened, Target: at.Key, Space: at.Key}
	if err := p.emitter.Append(ctx, fact); err != nil {
		return fmt.Errorf("stream: space %s opened: %w", at.Key, err)
	}
	return nil
}

func (p *Presence) closed(
	ctx context.Context,
	at scope.Scope,
) {
	if at.Kind != scope.ScopeSpace {
		return
	}
	fact := event.Fact{ID: uuid.NewString(), Name: event.SpaceClosed, Target: at.Key, Space: at.Key}
	if err := p.emitter.Append(ctx, fact); err != nil {
		slog.WarnContext(ctx, "stream: space closed", "space", at.Key, "err", err)
	}
}

func (p *Presence) announce(
	at scope.Scope,
	count int,
) {
	if at.Kind != scope.ScopeChat {
		return
	}
	p.sink.Publish(presenceFrame(at.Key, count))
}

func presenceFrame(
	threadID string,
	viewers int,
) (
	frame event.Frame,
) {
	frame = event.Frame{
		T:     event.FrameEntity,
		Scope: string(scope.ScopeSpaces),
		Kind:  string(event.KindPresence),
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
	a event.Frame,
	b event.Frame,
) (
	order int,
) {
	return cmp.Compare(a.ID, b.ID)
}
