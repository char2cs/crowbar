package retry

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/argument"
	"github.com/char2cs/crowbar/api/internal/domain"
)

type retryService struct {
	retrier Retrier
}

func (s *retryService) Retry(
	ctx context.Context,
	id string,
) error {
	if err := argument.RequireThread(id); err != nil {
		return fmt.Errorf("thread: retry: %w", err)
	}
	if err := s.retrier.Retry(ctx, domain.ThreadID(id)); err != nil {
		return fmt.Errorf("thread: retry %s: %w", id, err)
	}
	return nil
}
