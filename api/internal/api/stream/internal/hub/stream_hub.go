package hub

import (
	"context"
	"fmt"
	"maps"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/filter"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/follow"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport/connection"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
)

const hubSubscriber = "stream"

type streamHub struct {
	epoch     string
	done      <-chan struct{}
	admission *filter.Admission
	presence  *presence.Registry
	sessions  *SessionSet
	read      *join.Reads
	reads     map[subscription.Kind]topic.Source
	deltas    map[subscription.Kind]join.Deltas
	chat      follow.Attacher
}

func (h *streamHub) Open(
	c *connection.Link,
) (
	session transport.Session,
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
	head topic.Head,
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
	kind subscription.Kind,
) (
	served bool,
) {
	if kind == subscription.Chat {
		return h.chat != nil
	}
	_, served = h.reads[kind]
	return served
}

func New(
	ctx context.Context,
	bus join.Bus,
	head topic.Head,
	admission *filter.Admission,
	members *presence.Registry,
	sessions *SessionSet,
	reads map[subscription.Kind]topic.Source,
	deltas map[subscription.Kind]join.Deltas,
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
	if spaces, listed := hub.reads[subscription.Spaces]; listed {
		hub.reads[subscription.Spaces] = presence.NewReader(spaces, members)
	}
	if err := hub.subscribe(ctx, bus, head); err != nil {
		return nil, err
	}
	return hub, nil
}
