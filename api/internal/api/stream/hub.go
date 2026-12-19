package stream

import (
	"context"
	"fmt"
	"maps"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const hubSubscriber = "stream"

var (
	ErrHubClosed = problem.New(problem.Unavailable, "stream: shutting down")
	ErrNoSource  = problem.New(problem.InvalidArgument, "stream: no source serves the scope")
)

type Hub struct {
	epoch     string
	done      <-chan struct{}
	admission *ScopeAdmission
	presence  *Presence
	sessions  *Sessions
	read      *Read
	reads     map[ScopeKind]ReadReader
	deltas    map[ScopeKind]HubDeltas
	chat      FollowAttacher
}

func NewHub(
	ctx context.Context,
	bus HubBus,
	head SourceSpacesHead,
	admission *ScopeAdmission,
	presence *Presence,
	sessions *Sessions,
	reads map[ScopeKind]ReadReader,
	deltas map[ScopeKind]HubDeltas,
	chat FollowAttacher,
) (
	hub *Hub,
	err error,
) {
	hub = &Hub{
		epoch:     uuid.NewString(),
		done:      ctx.Done(),
		admission: admission,
		presence:  presence,
		sessions:  sessions,
		read:      NewRead(ctx.Done()),
		reads:     maps.Clone(reads),
		deltas:    deltas,
		chat:      chat,
	}
	if spaces, listed := hub.reads[ScopeSpaces]; listed {
		hub.reads[ScopeSpaces] = presenceReader{inner: spaces, presence: presence}
	}
	if err := hub.subscribe(ctx, bus, head); err != nil {
		return nil, err
	}
	return hub, nil
}

func (h *Hub) Open(
	c *Connection,
) (
	session DispatchSession,
	err error,
) {
	select {
	case <-h.done:
		return nil, ErrHubClosed
	default:
	}
	opened := newHubSession(h, c)
	h.sessions.add(opened)
	c.Push(wire.Ready(h.epoch))
	return opened, nil
}

func (h *Hub) subscribe(
	ctx context.Context,
	bus HubBus,
	head SourceSpacesHead,
) (
	err error,
) {
	cursor, err := head.Head(ctx)
	if err != nil {
		return fmt.Errorf("stream: hub head: %w", err)
	}
	if err := bus.Subscribe(ctx, hubSubscriber, cursor, h.deliver); err != nil {
		return fmt.Errorf("stream: hub subscribe: %w", err)
	}
	return nil
}

func (h *Hub) deliver(
	ctx context.Context,
	fact event.Fact,
) (
	err error,
) {
	for _, session := range h.sessions.all() {
		session.deliver(ctx, fact)
	}
	return nil
}

func (h *Hub) serves(
	kind ScopeKind,
) (
	served bool,
) {
	if kind == ScopeChat {
		return h.chat != nil
	}
	_, served = h.reads[kind]
	return served
}
