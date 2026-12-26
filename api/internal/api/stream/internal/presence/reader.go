package presence

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
)

type reader struct {
	inner    topic.Source
	presence *Registry
}

func NewReader(
	inner topic.Source,
	presence *Registry,
) topic.Source {
	return reader{inner: inner, presence: presence}
}

func (r reader) Read(
	ctx context.Context,
	key string,
) (
	snap topic.Snapshot,
	err error,
) {
	snap, err = r.inner.Read(ctx, key)
	if err != nil {
		return topic.Snapshot{}, err
	}
	snap.Frames = append(snap.Frames, r.presence.Rows()...)
	return snap, nil
}
