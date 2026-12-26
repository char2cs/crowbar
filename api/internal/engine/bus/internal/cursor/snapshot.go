package cursor

import (
	"context"
	"fmt"
)

func Snapshot(
	ctx context.Context,
	heads map[string]Head,
	read func(
		ctx context.Context,
	) error,
) (
	offsets Cursor,
	err error,
) {
	offsets = make(Cursor, len(heads))
	for source, head := range heads {
		seq, err := head.Head(ctx)
		if err != nil {
			return nil, fmt.Errorf("cursor: snapshot: head %s: %w", source, err)
		}
		offsets[source] = seq
	}
	if err := read(ctx); err != nil {
		return nil, fmt.Errorf("cursor: snapshot: read: %w", err)
	}
	return offsets, nil
}
