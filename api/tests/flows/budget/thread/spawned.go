package thread

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
)

func (s scene) spawns(
	ctx context.Context,
) (
	samples limit.Samples,
	err error,
) {
	for range actions {
		elapsed, spawnErr := s.spawn(ctx, uuid.NewString(), uuid.NewString())
		if spawnErr != nil {
			return samples, fmt.Errorf("runner spawned: %w", spawnErr)
		}
		samples = append(samples, elapsed)
	}
	return samples, nil
}

func (s scene) spawn(
	ctx context.Context,
	id string,
	prompt string,
) (
	elapsed time.Duration,
	err error,
) {
	ctx, cancel := context.WithTimeout(ctx, stepTimeout)
	defer cancel()
	thread := session.Thread{ID: id, Folder: s.where.Folder, Prompt: prompt}
	request, err := thread.Request(s.where.Space)
	if err != nil {
		return 0, err
	}
	start := time.Now()
	if _, err = s.open.Call(ctx, request); err != nil {
		return 0, err
	}
	at, err := s.awaitRecord(ctx, "the provider process", prompt, s.provider.Launched)
	if err != nil {
		return 0, err
	}
	return at.Sub(start), nil
}

func (s scene) awaitRecord(
	ctx context.Context,
	what string,
	needle string,
	look func(string) (time.Time, bool, error),
) (
	at time.Time,
	err error,
) {
	err = session.Until(ctx, what, func(
		context.Context,
	) (
		found bool,
		lookErr error,
	) {
		at, found, lookErr = look(needle)
		return found, lookErr
	})
	return at, err
}
