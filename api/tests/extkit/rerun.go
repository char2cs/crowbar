package extkit

import (
	"context"
	"errors"
	"fmt"
)

func (s *HarnessSession) Rerun(
	ctx context.Context,
	subject RerunSubject,
) (
	err error,
) {
	if err = s.ensureOn(ctx, subject); err != nil {
		return fmt.Errorf("rerun: %w", err)
	}
	for _, id := range subject.Actions {
		err = errors.Join(err, s.rerunAction(ctx, subject, id))
	}
	return err
}

func (s *HarnessSession) rerunAction(
	ctx context.Context,
	subject RerunSubject,
	id string,
) (
	err error,
) {
	clean, err := s.sameKey(ctx, subject, id)
	if err != nil {
		return fmt.Errorf("rerun %s: same key: %w", id, err)
	}
	for _, fact := range writeFacts() {
		if factErr := s.afterPartial(ctx, subject, id, fact, clean); factErr != nil {
			err = errors.Join(err, fmt.Errorf("rerun %s: partial at %s: %w", id, fact, factErr))
		}
	}
	return err
}

func (s *HarnessSession) sameKey(
	ctx context.Context,
	subject RerunSubject,
	id string,
) (
	clean map[string]int,
	err error,
) {
	space, action, err := s.prepared(ctx, subject, id)
	if err != nil {
		return nil, err
	}
	key := newKey()
	first, firstErr := s.actKeyed(ctx, subject.ID, action, key)
	once, err := s.settled(ctx, space)
	if err != nil {
		return nil, err
	}
	second, secondErr := s.actKeyed(ctx, subject.ID, action, key)
	twice, err := s.settled(ctx, space)
	if err != nil {
		return nil, err
	}
	if (firstErr == nil) != (secondErr == nil) || first != second {
		return nil, errors.Join(ErrChanged, firstErr, secondErr)
	}
	return once.shape(), errors.Join(twice.sameShape(once.shape()), twice.faults())
}

func (s *HarnessSession) afterPartial(
	ctx context.Context,
	subject RerunSubject,
	id string,
	fact string,
	clean map[string]int,
) error {
	space, action, err := s.prepared(ctx, subject, id)
	if err != nil {
		return err
	}
	killed, err := s.killAt(ctx, fact, func(inner context.Context) error {
		_, actErr := s.actKeyed(inner, subject.ID, action, newKey())
		return actErr
	})
	if err != nil || !killed {
		return err
	}
	if _, err = s.actKeyed(ctx, subject.ID, action, newKey()); err != nil {
		return fmt.Errorf("re-run: %w", err)
	}
	after, err := s.settled(ctx, space)
	if err != nil {
		return err
	}
	return errors.Join(after.sameShape(clean), after.faults())
}

func (s *HarnessSession) prepared(
	ctx context.Context,
	subject RerunSubject,
	id string,
) (
	space string,
	action HarnessAction,
	err error,
) {
	space, err = s.seedSpace(ctx, subject)
	if err != nil {
		return "", HarnessAction{}, err
	}
	action, err = s.actionFor(ctx, subject, id, space)
	return space, action, err
}
