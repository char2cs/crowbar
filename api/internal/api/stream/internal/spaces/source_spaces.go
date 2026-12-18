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

const SpaceEntityKind = "space"

type SourceSpaces struct {
	spaces SourceSpacesLister
	head   SourceSpacesHead
}

func NewSourceSpaces(
	spaces SourceSpacesLister,
	head SourceSpacesHead,
) *SourceSpaces {
	return &SourceSpaces{spaces: spaces, head: head}
}

func (s *SourceSpaces) Read(
	ctx context.Context,
	_ string,
) (
	snap read.ReadSnapshot,
	err error,
) {
	cursor, err := s.head.Head(ctx)
	if err != nil {
		return read.ReadSnapshot{}, fmt.Errorf("stream: spaces head: %w", err)
	}
	listed, err := s.spaces.List(ctx)
	if err != nil {
		return read.ReadSnapshot{}, fmt.Errorf("stream: list spaces: %w", err)
	}
	for _, view := range model.SpaceViewsOf(listed) {
		frame, err := spaceFrame(view)
		if err != nil {
			return read.ReadSnapshot{}, err
		}
		snap.Frames = append(snap.Frames, frame)
	}
	snap.Cursor = cursor
	return snap, nil
}

func (s *SourceSpaces) Upserted(
	held space.Space,
) (
	delta read.ReadDelta,
	err error,
) {
	frame, err := spaceFrame(model.SpaceViewOf(held))
	if err != nil {
		return read.ReadDelta{}, err
	}
	return read.ReadDelta{Frame: frame}, nil
}

func (s *SourceSpaces) Removed(
	id string,
) (
	delta read.ReadDelta,
) {
	return read.ReadDelta{Frame: event.Frame{T: event.FrameEntity, Kind: SpaceEntityKind, ID: id, Gone: true}}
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
	return event.Frame{T: event.FrameEntity, Kind: SpaceEntityKind, ID: view.ID, Data: data}, nil
}
