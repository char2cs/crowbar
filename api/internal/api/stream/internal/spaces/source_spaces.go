package spaces

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

const EntityKind = "space"

type Source interface {
	read.Reader
	Upserted(held space.Space) (delta read.Delta, err error)
	Removed(id string) (delta read.Delta)
}

type source struct {
	spaces Lister
	head   Head
}

func NewSource(
	spaces Lister,
	head Head,
) Source {
	return &source{spaces: spaces, head: head}
}

func (s *source) Read(
	ctx context.Context,
	_ string,
) (
	snap read.Snapshot,
	err error,
) {
	cursor, err := s.head.Head(ctx)
	if err != nil {
		return read.Snapshot{}, fmt.Errorf("stream: spaces head: %w", err)
	}
	listed, err := s.spaces.List(ctx)
	if err != nil {
		return read.Snapshot{}, fmt.Errorf("stream: list spaces: %w", err)
	}
	for _, view := range model.SpaceViewsOf(listed) {
		frame, err := spaceFrame(view)
		if err != nil {
			return read.Snapshot{}, err
		}
		snap.Frames = append(snap.Frames, frame)
	}
	snap.Cursor = cursor
	return snap, nil
}

func (s *source) Upserted(
	held space.Space,
) (
	delta read.Delta,
	err error,
) {
	frame, err := spaceFrame(model.SpaceViewOf(held))
	if err != nil {
		return read.Delta{}, err
	}
	return read.Delta{Frame: frame}, nil
}

func (s *source) Removed(
	id string,
) (
	delta read.Delta,
) {
	return read.Delta{Frame: event.Frame{T: event.FrameEntity, Kind: EntityKind, ID: id, Gone: true}}
}

func spaceFrame(
	view model.SpaceView,
) (
	frame event.Frame,
	err error,
) {
	data, err := json.Marshal(view)
	if err != nil {
		return event.Frame{}, fmt.Errorf("stream: encode space %s: %w", view.ID, err)
	}
	return event.Frame{T: event.FrameEntity, Kind: EntityKind, ID: view.ID, Data: data}, nil
}
