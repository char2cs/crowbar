package operation

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/space"
	"github.com/char2cs/crowbar/api/internal/app/model/operationview"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Source struct {
	operations Lister
	head       topic.Head
}

func NewSource(
	operations Lister,
	head topic.Head,
) *Source {
	return &Source{operations: operations, head: head}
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
		return topic.Snapshot{}, fmt.Errorf("stream: operations head: %w", err)
	}
	listed, err := s.operations.List(ctx)
	if err != nil {
		return topic.Snapshot{}, fmt.Errorf("stream: list operations: %w", err)
	}
	for _, view := range operationview.ViewsOf(listed) {
		frame, err := space.EntityFrame(string(wire.KindOperation), view.ID, view)
		if err != nil {
			return topic.Snapshot{}, err
		}
		snap.Frames = append(snap.Frames, frame)
	}
	snap.Cursor = cursor
	return snap, nil
}

func (s *Source) Upserted(
	held operation.Operation,
) (
	delta topic.Delta,
	err error,
) {
	view := operationview.ViewOf(held)
	frame, err := space.EntityFrame(string(wire.KindOperation), view.ID, view)
	if err != nil {
		return topic.Delta{}, err
	}
	return topic.Delta{Frame: frame}, nil
}
