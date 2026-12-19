package stream

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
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
	snap ReadSnapshot,
	err error,
) {
	cursor, err := s.head.Head(ctx)
	if err != nil {
		return ReadSnapshot{}, fmt.Errorf("stream: operations head: %w", err)
	}
	listed, err := s.operations.List(ctx)
	if err != nil {
		return ReadSnapshot{}, fmt.Errorf("stream: list operations: %w", err)
	}
	for _, view := range model.OperationViewsOf(listed) {
		frame, err := entityFrame(string(wire.KindOperation), view.ID, view)
		if err != nil {
			return ReadSnapshot{}, err
		}
		snap.Frames = append(snap.Frames, frame)
	}
	snap.Cursor = cursor
	return snap, nil
}

func (s *SourceOperations) Upserted(
	held operation.Operation,
) (
	delta ReadDelta,
	err error,
) {
	view := model.OperationViewOf(held)
	frame, err := entityFrame(string(wire.KindOperation), view.ID, view)
	if err != nil {
		return ReadDelta{}, err
	}
	return ReadDelta{Frame: frame}, nil
}
