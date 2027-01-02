package structure

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
)

type structureService struct {
	mover     Mover
	canceller MoveCanceller
	deleter   Deleter
}

func (s *structureService) Move(
	ctx context.Context,
	req MoveRequest,
) error {
	if req.Space == "" {
		return fmt.Errorf("thread: move: %w", threadargument.ErrSpaceRequired)
	}
	if err := threadargument.RequireThread(req.ID); err != nil {
		return fmt.Errorf("thread: move: %w", err)
	}
	if err := s.mover.MoveThread(ctx, structure.MoveThreadRequest(req)); err != nil {
		return fmt.Errorf("thread: move %s: %w", req.ID, err)
	}
	return nil
}

func (s *structureService) CancelMove(
	ctx context.Context,
	id string,
	reason string,
) error {
	if err := threadargument.RequireThread(id); err != nil {
		return fmt.Errorf("thread: cancel move: %w", err)
	}
	if err := s.canceller.CancelMove(ctx, id, reason); err != nil {
		return fmt.Errorf("thread: cancel move %s: %w", id, err)
	}
	return nil
}

func (s *structureService) Delete(
	ctx context.Context,
	req DeleteRequest,
) (
	taken []string,
	err error,
) {
	if err = threadargument.RequireThread(req.ID); err != nil {
		return nil, fmt.Errorf("thread: delete: %w", err)
	}
	taken, err = s.deleter.Thread(ctx, structure.DeleteRequest(req))
	if err != nil {
		return nil, fmt.Errorf("thread: delete %s: %w", req.ID, err)
	}
	return taken, nil
}

func New(
	mover Mover,
	canceller MoveCanceller,
	deleter Deleter,
) Structure {
	return &structureService{mover: mover, canceller: canceller, deleter: deleter}
}
