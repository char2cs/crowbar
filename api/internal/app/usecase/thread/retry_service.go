package thread

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type retryService struct {
	retrier Retrier
}

func (s *retryService) Retry(
	ctx context.Context,
	id string,
) error {
	if err := requireThread(id); err != nil {
		return fmt.Errorf("thread: retry: %w", err)
	}
	if err := s.retrier.Retry(ctx, thread.ID(id)); err != nil {
		return fmt.Errorf("thread: retry %s: %w", id, err)
	}
	return nil
}
