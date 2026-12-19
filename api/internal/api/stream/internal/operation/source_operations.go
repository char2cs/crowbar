package operation

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/space"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Source interface {
	read.Reader
	Upserted(held operation.Operation) (delta read.Delta, err error)
}

type source struct {
	operations Lister
	head       Head
}

func NewSource(
	operations Lister,
	head Head,
) Source {
	return &source{operations: operations, head: head}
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
		return read.Snapshot{}, fmt.Errorf("stream: operations head: %w", err)
	}
	listed, err := s.operations.List(ctx)
	if err != nil {
		return read.Snapshot{}, fmt.Errorf("stream: list operations: %w", err)
	}
	for _, view := range model.OperationViewsOf(listed) {
		frame, err := space.EntityFrame(string(wire.KindOperation), view.ID, view)
		if err != nil {
			return read.Snapshot{}, err
		}
		snap.Frames = append(snap.Frames, frame)
	}
	snap.Cursor = cursor
	return snap, nil
}

func (s *source) Upserted(
	held operation.Operation,
) (
	delta read.Delta,
	err error,
) {
	view := model.OperationViewOf(held)
	frame, err := space.EntityFrame(string(wire.KindOperation), view.ID, view)
	if err != nil {
		return read.Delta{}, err
	}
	return read.Delta{Frame: frame}, nil
}
