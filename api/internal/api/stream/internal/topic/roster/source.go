package roster

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/app/model/spaceview"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Source struct {
	spaces Lister
	head   topic.Head
}

func NewSource(
	spaces Lister,
	head topic.Head,
) *Source {
	return &Source{spaces: spaces, head: head}
}

func (s *Source) Read(
	ctx context.Context,
	_ string,
) (
	snap topic.Snapshot,
	err error,
) {
	cursor, err := s.head.Head(ctx)
	if err != nil {
		return topic.Snapshot{}, fmt.Errorf("stream: spaces head: %w", err)
	}
	listed, err := s.spaces.List(ctx)
	if err != nil {
		return topic.Snapshot{}, fmt.Errorf("stream: list spaces: %w", err)
	}
	for _, view := range spaceview.ViewsOf(listed) {
		frame, err := spaceFrame(view)
		if err != nil {
			return topic.Snapshot{}, err
		}
		snap.Frames = append(snap.Frames, frame)
	}
	snap.Cursor = cursor
	return snap, nil
}

func (s *Source) Upserted(
	held space.Space,
) (
	delta topic.Delta,
	err error,
) {
	frame, err := spaceFrame(spaceview.ViewOf(held))
	if err != nil {
		return topic.Delta{}, err
	}
	return topic.Delta{Frame: frame}, nil
}

func (s *Source) Removed(
	id string,
) (
	delta topic.Delta,
) {
	return topic.Delta{Frame: wire.Frame{T: wire.FrameEntity, Kind: string(wire.KindSpace), ID: id, Gone: true}}
}

func spaceFrame(
	view spaceview.View,
) (
	frame wire.Frame,
	err error,
) {
	data, err := json.Marshal(view)
	if err != nil {
		return wire.Frame{}, fmt.Errorf("stream: encode space %s: %w", view.ID, err)
	}
	return wire.Frame{T: wire.FrameEntity, Kind: string(wire.KindSpace), ID: view.ID, Data: data}, nil
}
