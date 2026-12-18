package hub

import (
	"context"
	"fmt"
	"maps"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/conn"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/dispatch"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/filter"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/follow"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/scope"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/spaces"
	"github.com/char2cs/crowbar/api/internal/domain/event"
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
	admission *filter.ScopeAdmission
	presence  *presence.Presence
	sessions  *Sessions
	read      *join.Read
	reads     map[scope.ScopeKind]read.ReadReader
	deltas    map[scope.ScopeKind]join.HubDeltas
	chat      follow.FollowAttacher
}

func NewHub(
	ctx context.Context,
	bus join.HubBus,
	head spaces.SourceSpacesHead,
	admission *filter.ScopeAdmission,
	members *presence.Presence,
	sessions *Sessions,
	reads map[scope.ScopeKind]read.ReadReader,
	deltas map[scope.ScopeKind]join.HubDeltas,
	chat follow.FollowAttacher,
) (
	hub *Hub,
	err error,
) {
	hub = &Hub{
		epoch:     uuid.NewString(),
		done:      ctx.Done(),
		admission: admission,
		presence:  members,
		sessions:  sessions,
		read:      join.NewRead(ctx.Done()),
		reads:     maps.Clone(reads),
		deltas:    deltas,
		chat:      chat,
	}
	if spaces, listed := hub.reads[scope.ScopeSpaces]; listed {
		hub.reads[scope.ScopeSpaces] = presence.PresenceReader{Inner: spaces, Presence: members}
	}
	if err := hub.subscribe(ctx, bus, head); err != nil {
		return nil, err
	}
	return hub, nil
}

func (h *Hub) Open(
	c *conn.Connection,
) (
	session dispatch.DispatchSession,
	err error,
) {
	select {
	case <-h.done:
		return nil, ErrHubClosed
	default:
	}
	opened := newHubSession(h, c)
	h.sessions.add(opened)
	c.Push(event.Ready(h.epoch))
	return opened, nil
}

func (h *Hub) subscribe(
	ctx context.Context,
	bus join.HubBus,
	head spaces.SourceSpacesHead,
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
	kind scope.ScopeKind,
) (
	served bool,
) {
	if kind == scope.ScopeChat {
		return h.chat != nil
	}
	_, served = h.reads[kind]
	return served
}
