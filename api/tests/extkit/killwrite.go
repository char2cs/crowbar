package extkit

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	killGrace            = time.Second
	factExtensionChanged = "extension.changed"
	factFolderCreated    = "folder.created"
	factFolderChanged    = "folder.changed"
	factFolderDeleted    = "folder.deleted"
	factThreadCreated    = "thread.created"
	factThreadMoved      = "thread.moved"
	factDecorations      = "decorations.changed"
	factOperation        = "operation.changed"
)

var ErrNoUpdate = errors.New("extkit: subject names no update package to kill during")

var ErrNoMigrate = errors.New("extkit: subject names no migrating update package to kill during")

var ErrNoWrite = errors.New("extkit: the engine was never killed at a durable write")

func writeFacts() []string {
	return []string{
		factExtensionChanged,
		factFolderCreated,
		factFolderChanged,
		factFolderDeleted,
		factThreadCreated,
		factThreadMoved,
		factDecorations,
		factOperation,
	}
}

func (s *HarnessSession) KillWrite(
	ctx context.Context,
	subject RerunSubject,
) (
	err error,
) {
	if err = s.ensureOn(ctx, subject); err != nil {
		return fmt.Errorf("kill write: %w", err)
	}
	if err = requireReinstallable(subject); err != nil {
		return fmt.Errorf("kill write: %w", err)
	}
	space, err := s.seedSpace(ctx, subject)
	if err != nil {
		return fmt.Errorf("kill write: %w", err)
	}
	before, err := s.settled(ctx, space)
	if err != nil {
		return fmt.Errorf("kill write: %w", err)
	}
	steps, err := transitions(subject)
	if err != nil {
		return fmt.Errorf("kill write: %w", err)
	}
	for _, step := range steps {
		err = errors.Join(err, s.killTransition(ctx, subject, space, before, step))
	}
	return err
}

func (s *HarnessSession) killTransition(
	ctx context.Context,
	subject RerunSubject,
	space string,
	before rerunTree,
	step killwriteTransition,
) (
	err error,
) {
	kills := 0
	for _, fact := range step.facts {
		killed, killErr := s.killDuring(ctx, subject, step, fact)
		if killErr != nil {
			err = errors.Join(err, fmt.Errorf("kill write %s at %s: %w", step.name, fact, killErr))
			continue
		}
		if !killed {
			continue
		}
		kills++
		if recoverErr := s.recovered(ctx, subject, space, before); recoverErr != nil {
			err = errors.Join(err, fmt.Errorf("kill write %s at %s: %w", step.name, fact, recoverErr))
		}
	}
	if kills == 0 {
		err = errors.Join(err, fmt.Errorf("kill write %s: %w", step.name, ErrNoWrite))
	}
	return err
}

func (s *HarnessSession) killDuring(
	ctx context.Context,
	subject RerunSubject,
	step killwriteTransition,
	fact string,
) (
	killed bool,
	err error,
) {
	if err = step.ready(ctx, s, subject); err != nil {
		return false, err
	}
	return s.killAt(ctx, fact, func(inner context.Context) error {
		return step.fire(inner, s, subject)
	})
}

func (s *HarnessSession) recovered(
	ctx context.Context,
	subject RerunSubject,
	space string,
	before rerunTree,
) error {
	if err := s.checkIntact(ctx, subject, space, before); err != nil {
		return err
	}
	if err := s.ensureOn(ctx, subject); err != nil {
		return err
	}
	after, err := s.settled(ctx, space)
	if err != nil {
		return err
	}
	return errors.Join(before.reclaimed(after), after.faults())
}

func (s *HarnessSession) checkIntact(
	ctx context.Context,
	subject RerunSubject,
	space string,
	before rerunTree,
) error {
	tree, err := s.settled(ctx, space)
	if err != nil {
		return err
	}
	return errors.Join(before.lost(tree), tree.faults(), s.threadsOpen(ctx, space, tree), s.listedOnce(ctx, subject.ID))
}

func (s *HarnessSession) listedOnce(
	ctx context.Context,
	id string,
) error {
	held, err := s.List(ctx)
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
		return fmt.Errorf("extension %s listed %d times: %w", id, listed, ErrDuplicate)
	}
	return nil
}

func (s *HarnessSession) killAt(
	ctx context.Context,
	fact string,
	trigger func(context.Context) error,
) (
	killed bool,
	err error,
) {
	armed, cancel := context.WithCancel(ctx)
	defer cancel()
	err = s.CrashAt(armed, fact, s.untilKilled(cancel, trigger))
	if err == nil {
		return true, nil
	}
	if !errors.Is(err, context.Canceled) || ctx.Err() != nil {
		return false, err
	}
	return s.unkilled(ctx)
}

func (s *HarnessSession) unkilled(
	ctx context.Context,
) (
	killed bool,
	err error,
) {
	disarmErr := s.disarm(ctx)
	if disarmErr == nil {
		return false, s.Restart(ctx)
	}
	select {
	case <-s.engine.Exited():
	case <-ctx.Done():
		return false, errors.Join(disarmErr, ctx.Err())
	}
	if s.engine.ExitCode() != KillExitCode {
		return false, disarmErr
	}
	s.client.Close()
	return true, s.boot(ctx)
}

func (s *HarnessSession) untilKilled(
	cancel context.CancelFunc,
	trigger func(context.Context) error,
) func(context.Context) error {
	return func(ctx context.Context) error {
		err := trigger(ctx)
		grace := time.NewTimer(killGrace)
		defer grace.Stop()
		select {
		case <-s.engine.Exited():
		case <-grace.C:
			cancel()
		case <-ctx.Done():
		}
		return err
	}
}
