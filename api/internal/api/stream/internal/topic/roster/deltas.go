package roster

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type deltas struct {
	source *Source
}

func NewDeltas(
	source *Source,
) join.Deltas {
	return &deltas{source: source}
}

func (d *deltas) Deltas(
	ctx context.Context,
	_ subscription.Scope,
	fact event.Fact,
) (
	held []topic.Delta,
	err error,
) {
	if fact.Name == event.ExtensionChanged {
		return []topic.Delta{signalled(fact)}, nil
	}
	if fact.Name == event.SpaceDeleted {
		return []topic.Delta{sequenced(fact, d.source.Removed(fact.Target))}, nil
	}
	if fact.Name == event.SpaceChanged {
		return d.changed(ctx, fact)
	}
	return nil, nil
}

func (d *deltas) changed(
	ctx context.Context,
	fact event.Fact,
) (
	held []topic.Delta,
	err error,
) {
	listed, err := d.source.spaces.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("stream: list spaces: %w", err)
	}
	at := slices.IndexFunc(listed, func(s space.Space) bool { return s.ID == fact.Target })
	if at < 0 {
		return []topic.Delta{sequenced(fact, d.source.Removed(fact.Target))}, nil
	}
	delta, err := d.source.Upserted(listed[at])
	if err != nil {
		return nil, err
	}
	return []topic.Delta{sequenced(fact, delta)}, nil
}

func sequenced(
	fact event.Fact,
	delta topic.Delta,
) topic.Delta {
	delta.Source, delta.Seq = fact.Source, fact.Seq
	return delta
}

func signalled(
	fact event.Fact,
) topic.Delta {
	return topic.Delta{Frame: wire.Frame{
		T:    wire.FrameSignal,
		Kind: string(fact.Name),
		ID:   fact.Target,
		Data: fact.Payload,
	}}
}
