package stream

import "context"

type presenceReader struct {
	inner    ReadReader
	presence *Presence
}

func (r presenceReader) Read(
	ctx context.Context,
	key string,
) (
	snap ReadSnapshot,
	err error,
) {
	snap, err = r.inner.Read(ctx, key)
	if err != nil {
		return ReadSnapshot{}, err
	}
	snap.Frames = append(snap.Frames, r.presence.Rows()...)
	return snap, nil
}
