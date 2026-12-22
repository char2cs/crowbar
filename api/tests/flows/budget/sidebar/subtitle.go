package sidebar

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
)

const (
	writes          = 20
	twoLines        = "+2"
	subtitleTimeout = 30 * time.Second
)

func fileSubtitles(
	ctx context.Context,
	held sidebar,
) (
	verdict limit.Verdict,
	err error,
) {
	var samples limit.Samples
	for _, tree := range held.trees {
		if _, err = writeSubtitle(ctx, held, tree, oneLine); err != nil {
			return verdict, fmt.Errorf("file subtitle: %w", err)
		}
		elapsed, writeErr := writeSubtitle(ctx, held, tree, twoLines)
		if writeErr != nil {
			return verdict, fmt.Errorf("file subtitle: %w", writeErr)
		}
		samples = append(samples, elapsed)
	}
	return limit.Timed(limit.FileSubtitle(), samples, nil), nil
}

func writeSubtitle(
	ctx context.Context,
	held sidebar,
	tree worktree,
	mark string,
) (
	elapsed time.Duration,
	err error,
) {
	ctx, cancel := context.WithTimeout(ctx, subtitleTimeout)
	defer cancel()
	start := time.Now()
	if err = tree.change(); err != nil {
		return 0, err
	}
	err = session.Until(ctx, "the new subtitle", func(
		ctx context.Context,
	) (
		bool,
		error,
	) {
		decorated, readErr := session.ReadDecorations(ctx, held.open, held.where.Space)
		if readErr != nil {
			return false, readErr
		}
		said, sayErr := decorated.Saying(mark)
		return slices.Contains(said, tree.folder), sayErr
	})
	return time.Since(start), err
}
