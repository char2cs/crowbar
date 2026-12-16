package extkit

import (
	"context"
	"errors"
	"fmt"
)

func (s *HarnessSession) OffOn(
	ctx context.Context,
	subject RerunSubject,
) (
	err error,
) {
	if err = s.ensureOn(ctx, subject); err != nil {
		return fmt.Errorf("off on: %w", err)
	}
	if err = requireReinstallable(subject); err != nil {
		return fmt.Errorf("off on: %w", err)
	}
	space, err := s.seedSpace(ctx, subject)
	if err != nil {
		return fmt.Errorf("off on: %w", err)
	}
	before, err := s.settled(ctx, space)
	if err != nil {
		return fmt.Errorf("off on: %w", err)
	}
	for _, step := range offonSteps() {
		if err = s.offonStep(ctx, subject, space, before, step); err != nil {
			return fmt.Errorf("off on %s: %w", step.name, err)
		}
	}
	return nil
}

func (s *HarnessSession) offonStep(
	ctx context.Context,
	subject RerunSubject,
	space string,
	before rerunTree,
	step offonStep,
) error {
	if err := step.run(ctx, s, subject); err != nil {
		return err
	}
	after, err := s.settled(ctx, space)
	if err != nil {
		return err
	}
	return errors.Join(
		before.lost(after),
		after.faults(),
		s.threadsOpen(ctx, space, after),
		step.check(before, after),
	)
}
