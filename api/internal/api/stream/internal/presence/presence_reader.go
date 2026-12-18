package presence

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
)

type PresenceReader struct {
	Inner    read.ReadReader
	Presence *Presence
}

func (r PresenceReader) Read(
	ctx context.Context,
	key string,
) (
	snap read.ReadSnapshot,
	err error,
) {
	snap, err = r.Inner.Read(ctx, key)
	if err != nil {
		return read.ReadSnapshot{}, err
	}
	snap.Frames = append(snap.Frames, r.Presence.Rows()...)
	return snap, nil
}
