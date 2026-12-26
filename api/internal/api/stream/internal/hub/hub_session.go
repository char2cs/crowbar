package hub

import (
	"context"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/filter"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/follow"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport/connection"
	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const startTask = "stream.start-scope"

type hubSession struct {
	hub    *streamHub
	conn   *connection.Link
	filter *filter.Filter
	member *presence.Member
	tasks  sync.WaitGroup

	mu      sync.Mutex
	joins   map[string]*join.Join
	follows map[string]context.CancelFunc
}

func newHubSession(
	hub *streamHub,
	conn *connection.Link,
) *hubSession {
	return &hubSession{
		hub:     hub,
		conn:    conn,
		filter:  filter.New(),
		member:  presence.NewMember(hub.presence),
		joins:   map[string]*join.Join{},
		follows: map[string]context.CancelFunc{},
	}
}

func (s *hubSession) Sub(
	ctx context.Context,
	req wire.Request,
) {
	at, err := s.hub.admission.Admit(ctx, req.Scope, s.filter)
	if err != nil {
		s.conn.Push(subscription.Refusal(req.Scope, err))
		return
	}
	name := at.String()
	if !s.hub.serves(at.Kind) {
		s.conn.Push(subscription.Refusal(name, ErrNoSource))
		return
	}
	if !s.conn.ClaimSnapshot(name) {
		return
	}
	if at.Kind == subscription.Files && !s.filter.Holds(name) {
		s.start(ctx, at)
		return
	}
	if err := s.member.Join(ctx, at); err != nil {
		s.conn.EndSnapshot(name)
		s.conn.Push(subscription.Refusal(name, err))
		return
	}
	ctx = wire.WithWindowBytes(ctx, req.Bytes)
	if at.Kind == subscription.Chat {
		s.follow(ctx, at, req.Since)
		return
	}
	s.read(ctx, at)
}

func (s *hubSession) Unsub(
	at string,
) {
	parsed, err := subscription.Parse(at)
	if err != nil {
		return
	}
	s.release(context.Background(), parsed)
}

func (s *hubSession) Close() {
	s.hub.sessions.remove(s)
	s.mu.Lock()
	for _, cancel := range s.follows {
		cancel()
	}
	s.mu.Unlock()
	s.member.Close(context.Background())
	s.tasks.Wait()
}

func (s *hubSession) release(
	ctx context.Context,
	at subscription.Scope,
) {
	name := at.String()
	s.mu.Lock()
	s.drop(name)
	s.mu.Unlock()
	s.member.Leave(ctx, at)
}

func (s *hubSession) joinOf(
	name string,
) (
	joined *join.Join,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.joins[name]
}

func (s *hubSession) deliver(
	ctx context.Context,
	fact event.Fact,
) {
	for _, closed := range s.filter.Resync(fact) {
		s.resync(ctx, closed)
	}
	for _, name := range s.filter.Matching(fact) {
		s.offerFact(ctx, name, fact)
	}
}

func (s *hubSession) publish(
	f wire.Frame,
) {
	if !s.filter.Wants(f) {
		return
	}
	joined := s.joinOf(f.Scope)
	if joined == nil {
		return
	}
	s.offer(joined, topic.Delta{Frame: f})
}

func (s *hubSession) resync(
	ctx context.Context,
	closed wire.Frame,
) {
	at, err := subscription.Parse(closed.Scope)
	if err != nil {
		slog.WarnContext(ctx, "stream: resync", "scope", closed.Scope, "err", err)
		s.conn.Close(wire.CloseResync, closeReasonResync)
		return
	}
	s.mu.Lock()
	s.drop(closed.Scope)
	s.mu.Unlock()
	if at.Kind != subscription.Space {
		s.member.Leave(ctx, at)
	}
	s.conn.Purge(closed.Scope)
	s.conn.Push(closed)
}

func (s *hubSession) offerFact(
	ctx context.Context,
	name string,
	fact event.Fact,
) {
	joined := s.joinOf(name)
	scope, err := subscription.Parse(name)
	deltas, listed := s.hub.deltas[scope.Kind]
	unroutable := joined == nil || err != nil
	if unroutable || !listed {
		return
	}
	held, err := deltas.Deltas(ctx, scope, fact)
	if err != nil {
		slog.WarnContext(ctx, "stream: fact to deltas", "scope", name, "fact", fact.Name, "err", err)
		s.conn.Close(wire.CloseResync, closeReasonResync)
		return
	}
	for _, d := range held {
		s.offer(joined, d)
	}
}

func (s *hubSession) offer(
	joined *join.Join,
	d topic.Delta,
) {
	if !joined.Offer(d) {
		s.conn.Close(wire.CloseResync, closeReasonResync)
	}
}

func (s *hubSession) follow(
	ctx context.Context,
	scope subscription.Scope,
	since int64,
) {
	name := scope.String()
	if s.filter.Holds(name) {
		s.conn.EndSnapshot(name)
		return
	}
	followCtx, cancel := context.WithCancel(ctx)
	s.trackFollow(name, cancel)
	s.filter.Hold(scope)
	s.tasks.Go(func() {
		defer safego.Recover(follow.Task)
		s.runFollow(followCtx, scope, since)
	})
}

func (s *hubSession) runFollow(
	ctx context.Context,
	scope subscription.Scope,
	since int64,
) {
	err := follow.New(scope, s.conn).Run(ctx, s.hub.chat, since)
	if ctx.Err() != nil {
		return
	}
	s.release(ctx, scope)
	if err != nil {
		s.conn.Close(wire.CloseResync, closeReasonResync)
	}
}

func (s *hubSession) trackFollow(
	name string,
	cancel context.CancelFunc,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.follows[name] = cancel
}

const closeReasonResync = "resync"

func (s *hubSession) drop(
	name string,
) {
	if cancel := s.follows[name]; cancel != nil {
		cancel()
	}
	delete(s.follows, name)
	if joined := s.joins[name]; joined != nil {
		joined.Discard()
	}
	delete(s.joins, name)
	s.filter.Release(name)
	s.conn.EndSnapshot(name)
}

func (s *hubSession) start(
	ctx context.Context,
	at subscription.Scope,
) {
	startCtx, cancel := context.WithCancel(ctx)
	s.trackFollow(at.String(), cancel)
	s.filter.Hold(at)
	s.tasks.Go(func() {
		defer safego.Recover(startTask)
		s.runStart(startCtx, at)
	})
}

func (s *hubSession) runStart(
	ctx context.Context,
	at subscription.Scope,
) {
	if err := s.member.Join(ctx, at); err != nil {
		s.refuseStart(ctx, at.String(), err)
		return
	}
	joined := join.NewJoin(at, s.conn)
	if !s.enlist(ctx, at.String(), joined) {
		return
	}
	err := s.hub.read.Start(ctx, at, s.hub.reads[at.Kind], joined)
	if err != nil && ctx.Err() == nil {
		s.conn.Close(wire.CloseResync, closeReasonResync)
	}
}

func (s *hubSession) refuseStart(
	ctx context.Context,
	name string,
	err error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx.Err() != nil {
		return
	}
	s.drop(name)
	s.conn.Push(subscription.Refusal(name, err))
}

func (s *hubSession) enlist(
	ctx context.Context,
	name string,
	joined *join.Join,
) (
	current bool,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx.Err() != nil {
		return false
	}
	s.joins[name] = joined
	return true
}

func (s *hubSession) read(
	ctx context.Context,
	at subscription.Scope,
) {
	joined := join.NewJoin(at, s.conn)
	s.mu.Lock()
	s.joins[at.String()] = joined
	s.mu.Unlock()
	s.filter.Hold(at)
	if err := s.hub.read.Start(ctx, at, s.hub.reads[at.Kind], joined); err != nil {
		s.failRead(ctx, at, err)
	}
}

func (s *hubSession) failRead(
	ctx context.Context,
	at subscription.Scope,
	err error,
) {
	if problem.CodeOf(err) != problem.NotFound {
		s.conn.Close(wire.CloseResync, closeReasonResync)
		return
	}
	s.release(ctx, at)
	s.conn.Push(subscription.Refusal(at.String(), err))
}
