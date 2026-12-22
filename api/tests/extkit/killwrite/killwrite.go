package killwrite

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/extkit/crash"
	"github.com/char2cs/crowbar/api/tests/extkit/install"
	"github.com/char2cs/crowbar/api/tests/extkit/lifecycle"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/space"
	"github.com/char2cs/crowbar/api/tests/extkit/subject"
	"github.com/char2cs/crowbar/api/tests/extkit/tree"
)

var ErrNoUpdate = errors.New("extkit: subject names no update package to kill during")

var ErrNoMigrate = errors.New("extkit: subject names no migrating update package to kill during")

var ErrNoWrite = errors.New("extkit: the engine was never killed at a durable write")

func Write(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
) (
	err error,
) {
	if err = lifecycle.EnsureOn(ctx, s, subj); err != nil {
		return fmt.Errorf("kill write: %w", err)
	}
	if err = lifecycle.RequireReinstallable(subj); err != nil {
		return fmt.Errorf("kill write: %w", err)
	}
	spaceID, err := space.SeedSpace(ctx, s, subj)
	if err != nil {
		return fmt.Errorf("kill write: %w", err)
	}
	before, err := tree.Settled(ctx, s, spaceID)
	if err != nil {
		return fmt.Errorf("kill write: %w", err)
	}
	steps, err := transitions(subj)
	if err != nil {
		return fmt.Errorf("kill write: %w", err)
	}
	for _, step := range steps {
		err = errors.Join(err, killTransition(ctx, s, subj, spaceID, before, step))
	}
	return err
}

func killTransition(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
	spaceID string,
	before tree.Tree,
	step killwriteTransition,
) (
	err error,
) {
	kills := 0
	for _, fact := range step.facts {
		killed, killErr := killDuring(ctx, s, subj, step, fact)
		if killErr != nil {
			err = errors.Join(err, fmt.Errorf("kill write %s at %s: %w", step.name, fact, killErr))
			continue
		}
		if !killed {
			continue
		}
		kills++
		if recoverErr := recovered(ctx, s, subj, spaceID, before); recoverErr != nil {
			err = errors.Join(err, fmt.Errorf("kill write %s at %s: %w", step.name, fact, recoverErr))
		}
	}
	if kills == 0 {
		err = errors.Join(err, fmt.Errorf("kill write %s: %w", step.name, ErrNoWrite))
	}
	return err
}

func killDuring(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
	step killwriteTransition,
	fact string,
) (
	killed bool,
	err error,
) {
	if err = step.ready(ctx, s, subj); err != nil {
		return false, err
	}
	return crash.KillAt(ctx, s, fact, func(inner context.Context) error {
		return step.fire(inner, s, subj)
	})
}

func recovered(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
	spaceID string,
	before tree.Tree,
) error {
	if err := checkIntact(ctx, s, subj, spaceID, before); err != nil {
		return err
	}
	if err := lifecycle.EnsureOn(ctx, s, subj); err != nil {
		return err
	}
	after, err := tree.Settled(ctx, s, spaceID)
	if err != nil {
		return err
	}
	return errors.Join(before.Reclaimed(after), after.Faults())
}

func checkIntact(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
	spaceID string,
	before tree.Tree,
) error {
	layout, err := tree.Settled(ctx, s, spaceID)
	if err != nil {
		return err
	}
	return errors.Join(before.Lost(layout), layout.Faults(), tree.ThreadsOpen(ctx, s, spaceID, layout), listedOnce(ctx, s, subj.ID))
}

func listedOnce(
	ctx context.Context,
	s *session.Session,
	id string,
) error {
	held, err := install.List(ctx, s)
	if err != nil {
		return err
	}
	listed := 0
	for _, entry := range held {
		if entry.ID == id {
			listed++
		}
	}
	if listed > 1 {
		return fmt.Errorf("extension %s listed %d times: %w", id, listed, tree.ErrDuplicate)
	}
	return nil
}
