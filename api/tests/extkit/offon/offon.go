package offon

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/extkit/lifecycle"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/space"
	"github.com/char2cs/crowbar/api/tests/extkit/subject"
	"github.com/char2cs/crowbar/api/tests/extkit/tree"
)

func OffOn(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
) (
	err error,
) {
	if err = lifecycle.EnsureOn(ctx, s, subj); err != nil {
		return fmt.Errorf("off on: %w", err)
	}
	if err = lifecycle.RequireReinstallable(subj); err != nil {
		return fmt.Errorf("off on: %w", err)
	}
	spaceID, err := space.SeedSpace(ctx, s, subj)
	if err != nil {
		return fmt.Errorf("off on: %w", err)
	}
	before, err := tree.Settled(ctx, s, spaceID)
	if err != nil {
		return fmt.Errorf("off on: %w", err)
	}
	for _, step := range offonSteps() {
		if err = runStep(ctx, s, subj, spaceID, before, step); err != nil {
			return fmt.Errorf("off on %s: %w", step.name, err)
		}
	}
	return nil
}

func runStep(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
	spaceID string,
	before tree.Tree,
	step offonStep,
) error {
	if err := step.run(ctx, s, subj); err != nil {
		return err
	}
	after, err := tree.Settled(ctx, s, spaceID)
	if err != nil {
		return err
	}
	return errors.Join(
		before.Lost(after),
		after.Faults(),
		tree.ThreadsOpen(ctx, s, spaceID, after),
		step.check(before, after),
	)
}
