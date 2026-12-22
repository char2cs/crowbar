package space

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const stateRunning = "running"

func (s *space) purgeThreads(
	ctx context.Context,
	space string,
) error {
	records, err := s.threads.List(ctx, space)
	if err != nil {
		return fmt.Errorf("threads: %w", err)
	}
	for _, record := range records {
		if record.State != stateRunning {
			continue
		}
		if err = s.closer.Stop(ctx, record.ID); !goneOrNil(err) {
			return fmt.Errorf("stop thread %s: %w", record.ID, err)
		}
	}
	for _, record := range records {
		if _, err = s.closer.Delete(ctx, record.ID); !goneOrNil(err) {
			return fmt.Errorf("delete thread %s: %w", record.ID, err)
		}
	}
	return nil
}

func goneOrNil(
	err error,
) bool {
	return err == nil || problem.CodeOf(err) == problem.NotFound
}
