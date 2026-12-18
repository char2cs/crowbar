package presence

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
)

type reader struct {
	inner    read.Reader
	presence Presence
}

func NewReader(
	inner read.Reader,
	presence Presence,
) read.Reader {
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
