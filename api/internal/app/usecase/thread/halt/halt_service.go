package halt

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
)

type haltService struct {
	stopper Stopper
}

func (s *haltService) Stop(
	ctx context.Context,
	id string,
) error {
	if err := threadargument.RequireThread(id); err != nil {
		return fmt.Errorf("thread: stop: %w", err)
	}
	if err := s.stopper.Stop(ctx, id); err != nil {
		return fmt.Errorf("thread: stop %s: %w", id, err)
	}
	return nil
}

func (s *haltService) Kill(
	ctx context.Context,
	id string,
) error {
	if err := threadargument.RequireThread(id); err != nil {
		return fmt.Errorf("thread: kill: %w", err)
	}
	if err := s.stopper.Kill(ctx, id); err != nil {
		return fmt.Errorf("thread: kill %s: %w", id, err)
	}
	return nil
}

func (s *haltService) StopShell(
	ctx context.Context,
	id string,
	shellID string,
) error {
	if err := threadargument.RequireThread(id); err != nil {
		return fmt.Errorf("thread: stop shell: %w", err)
	}
	if shellID == "" {
		return fmt.Errorf("thread: stop shell: %w", ErrShellRequired)
	}
	if err := s.stopper.StopShell(ctx, id, shellID); err != nil {
		return fmt.Errorf("thread: stop shell %s of %s: %w", shellID, id, err)
	}
	return nil
}

func New(
	stopper Stopper,
) Halt {
	return &haltService{stopper: stopper}
}
