package operation

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/space"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type SourceOperations struct {
	operations SourceOperationsLister
	head       SourceOperationsHead
}

func NewSourceOperations(
	operations SourceOperationsLister,
	head SourceOperationsHead,
) *SourceOperations {
	return &SourceOperations{operations: operations, head: head}
}

func (s *SourceOperations) Read(
	ctx context.Context,
	_ string,
) (
	snap read.ReadSnapshot,
	err error,
) {
	cursor, err := s.head.Head(ctx)
	if err != nil {
		return read.ReadSnapshot{}, fmt.Errorf("stream: operations head: %w", err)
	}
	listed, err := s.operations.List(ctx)
	if err != nil {
		return read.ReadSnapshot{}, fmt.Errorf("stream: list operations: %w", err)
	}
	for _, view := range model.OperationViewsOf(listed) {
		frame, err := space.EntityFrame(string(event.KindOperation), view.ID, view)
		if err != nil {
			return read.ReadSnapshot{}, err
		}
		snap.Frames = append(snap.Frames, frame)
	}
	snap.Cursor = cursor
	return snap, nil
}

func (s *SourceOperations) Upserted(
	held operation.Operation,
) (
	delta read.ReadDelta,
	err error,
) {
	view := model.OperationViewOf(held)
	frame, err := space.EntityFrame(string(event.KindOperation), view.ID, view)
	if err != nil {
		return read.ReadDelta{}, err
	}
	return read.ReadDelta{Frame: frame}, nil
}
