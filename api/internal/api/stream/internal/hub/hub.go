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
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const hubSubscriber = "stream"

type failure string

const (
	ErrClosed   = failure("stream: shutting down")
	ErrNoSource = failure("stream: no source serves the scope")
)

func (f failure) Error() (message string) {
	return string(f)
}

func (f failure) Unwrap() (err error) {
	return problem.New(f.code(), string(f))
}

func (f failure) code() (code problem.Code) {
	switch f {
	case ErrClosed:
		return problem.Unavailable
	case ErrNoSource:
		return problem.InvalidArgument
	}
	return problem.Internal
}

type Hub interface {
	Open(c conn.Connection) (session dispatch.Session, err error)
}

type streamHub struct {
	epoch     string
	done      <-chan struct{}
	admission filter.Admission
	presence  presence.Presence
	sessions  Sessions
	read      join.Read
	reads     map[scope.Kind]read.Reader
	deltas    map[scope.Kind]join.Deltas
	chat      follow.Attacher
}

func New(
	ctx context.Context,
	bus join.Bus,
	head spaces.Head,
	admission filter.Admission,
	members presence.Presence,
	sessions Sessions,
	reads map[scope.Kind]read.Reader,
	deltas map[scope.Kind]join.Deltas,
	chat follow.Attacher,
) (
	opened Hub,
	err error,
) {
	hub := &streamHub{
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
	if spaces, listed := hub.reads[scope.Spaces]; listed {
		hub.reads[scope.Spaces] = presence.NewReader(spaces, members)
	}
	if err := hub.subscribe(ctx, bus, head); err != nil {
		return nil, err
	}
	return hub, nil
}

func (h *streamHub) Open(
	c conn.Connection,
) (
	session dispatch.Session,
	err error,
) {
	select {
	case <-h.done:
		return nil, ErrClosed
	default:
	}
	opened := newHubSession(h, c)
	h.sessions.add(opened)
	c.Push(wire.Ready(h.epoch))
	return opened, nil
}

func (h *streamHub) subscribe(
	ctx context.Context,
	bus join.Bus,
	head spaces.Head,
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

func (h *streamHub) deliver(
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

func (h *streamHub) serves(
	kind scope.Kind,
) (
	served bool,
) {
	if kind == scope.Chat {
		return h.chat != nil
	}
	_, served = h.reads[kind]
	return served
}
