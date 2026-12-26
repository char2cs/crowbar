package controlling

import (
	"context"
	"fmt"

	repooperation "github.com/char2cs/crowbar/api/internal/app/repository/operation"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type controlService struct {
	settler repooperation.Settler
	retrier Retrier
}

func (s *controlService) Cancel(
	ctx context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	if err := requireID(id); err != nil {
		return domainoperation.Operation{}, err
	}
	op, err := s.settler.Cancel(ctx, id)
	if err != nil {
		return domainoperation.Operation{}, fmt.Errorf("usecase/operation: cancel %s: %w", id, err)
	}
	return op, nil
}

func (s *controlService) Retry(
	ctx context.Context,
	space string,
	folder string,
) error {
	if space == "" || folder == "" {
		return problem.New(problem.InvalidArgument, "space and folder are required")
	}
	if err := s.retrier.Run(ctx, space, folder); err != nil {
		return fmt.Errorf("usecase/operation: retry %s: %w", folder, err)
	}
	return nil
}

func requireID(
	id string,
) error {
	if id == "" {
		return problem.New(problem.InvalidArgument, "operation id is required")
	}
	return nil
}

func New(
	settler repooperation.Settler,
	retrier Retrier,
) Controller {
	return &controlService{settler: settler, retrier: retrier}
}
