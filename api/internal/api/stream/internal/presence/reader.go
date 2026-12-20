package presence

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
)

type reader struct {
	inner    read.Source
	presence *Registry
}

func NewReader(
	inner read.Source,
	presence *Registry,
) read.Source {
	return reader{inner: inner, presence: presence}
}

func (r reader) Read(
	ctx context.Context,
	key string,
) (
	snap read.Snapshot,
	err error,
) {
	snap, err = r.inner.Read(ctx, key)
	if err != nil {
		return read.Snapshot{}, err
	}
	snap.Frames = append(snap.Frames, r.presence.Rows()...)
	return snap, nil
}
