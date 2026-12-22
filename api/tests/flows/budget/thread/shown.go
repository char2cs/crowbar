package thread

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
)

const (
	branchFmt    = "shown/%02d"
	stepTimeout  = 30 * time.Second
	shownTimeout = 5 * time.Minute
)

var errStreamEnded = errors.New("budget: the space stream ended")

func (s scene) shown(
	ctx context.Context,
) (
	samples limit.Samples,
	err error,
) {
	ctx, cancel := context.WithTimeout(ctx, shownTimeout)
	defer cancel()
	stream, err := s.open.Watch(ctx, s.where.Space)
	if err != nil {
		return nil, fmt.Errorf("chat shown: %w", err)
	}
	seen := follow(ctx, stream)
	defer func() {
		err = errors.Join(err, stream.Close())
		for range seen {
		}
	}()
	for index := range actions {
		elapsed, shownErr := s.show(ctx, seen, fmt.Sprintf(branchFmt, index))
		if shownErr != nil {
			return samples, fmt.Errorf("chat shown: %w", shownErr)
		}
		samples = append(samples, elapsed)
	}
	return samples, nil
}

func (s scene) show(
	ctx context.Context,
	seen <-chan sighting,
	branch string,
) (
	elapsed time.Duration,
	err error,
) {
	ctx, cancel := context.WithTimeout(ctx, stepTimeout)
	defer cancel()
	thread := session.Thread{ID: uuid.NewString(), Folder: s.where.Folder, Branch: branch}
	request, err := thread.Request(s.where.Space)
	if err != nil {
		return 0, err
	}
	posted := make(chan error, 1)
	start := time.Now()
	go func() {
		_, postErr := s.open.Call(ctx, request)
		posted <- postErr
	}()
	at, seenErr := awaitShown(ctx, seen, thread.ID)
	if err = errors.Join(seenErr, <-posted); err != nil {
		return 0, err
	}
	return at.Sub(start), s.settled(ctx, thread.ID)
}

func (s scene) settled(
	ctx context.Context,
	thread string,
) error {
	return session.Until(ctx, "the decorated worktree of "+thread, func(
		ctx context.Context,
	) (
		bool,
		error,
	) {
		tree, err := session.ReadTree(ctx, s.open, s.where.Space)
		if err != nil {
			return false, err
		}
		folder, _, found := tree.WorktreeOf(thread)
		if !found {
			return false, nil
		}
		held, err := session.ReadDecorations(ctx, s.open, s.where.Space)
		if err != nil {
			return false, err
		}
		return held.Subtitled(folder), nil
	})
}
