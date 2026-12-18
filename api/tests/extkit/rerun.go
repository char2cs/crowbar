package extkit

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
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
		if subject.shellOnly(id) {
			continue
		}
		err = errors.Join(err, s.retiring(ctx, func() error { return s.rerunAction(ctx, subject, id) }))
	}
	return err
}

func (r RerunSubject) shellOnly(
	id string,
) bool {
	_, called := r.Calls[id]
	return slices.Contains(r.Opening, id) && !called
}

func (s *HarnessSession) rerunAction(
	ctx context.Context,
	subject RerunSubject,
	id string,
) (
	err error,
) {
	clean, outcome, err := s.sameKey(ctx, subject, id)
	if err != nil {
		return fmt.Errorf("rerun %s: same key: %w", id, err)
	}
	for _, fact := range writeFacts() {
		if factErr := s.afterPartial(ctx, subject, id, fact, clean, outcome); factErr != nil {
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
	outcome error,
	err error,
) {
	space, action, err := s.prepared(ctx, subject, id)
	if err != nil {
		return nil, nil, err
	}
	key := newKey()
	first, firstErr := s.fireKeyed(ctx, subject, action, key)
	once, err := s.settled(ctx, space)
	if err != nil {
		return nil, nil, err
	}
	second, secondErr := s.fireKeyed(ctx, subject, action, key)
	twice, err := s.settled(ctx, space)
	if err != nil {
		return nil, nil, err
	}
	if !sameOutcome(firstErr, secondErr) || first != second {
		return nil, nil, errors.Join(ErrChanged, firstErr, secondErr)
	}
	return once.shape(), firstErr, errors.Join(twice.sameShape(once.shape()), twice.faults())
}

func (s *HarnessSession) afterPartial(
	ctx context.Context,
	subject RerunSubject,
	id string,
	fact string,
	clean map[string]int,
	outcome error,
) error {
	space, action, err := s.prepared(ctx, subject, id)
	if err != nil {
		return err
	}
	killed, err := s.killAt(ctx, fact, func(inner context.Context) error {
		_, actErr := s.fireKeyed(inner, subject, action, newKey())
		return actErr
	})
	if err != nil || !killed {
		return err
	}
	if _, err = s.fireKeyed(ctx, subject, action, newKey()); !sameOutcome(err, outcome) {
		return errors.Join(ErrCall, fmt.Errorf("re-run: outcome %v differs from the clean run's %v", err, outcome))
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
	space, bound, err := s.seedBound(ctx, subject)
	if err != nil {
		return "", HarnessAction{}, err
	}
	if err = s.setupFor(ctx, subject, id, space, bound); err != nil {
		return "", HarnessAction{}, err
	}
	action, err = s.actionFor(ctx, subject, id, space, bound)
	return space, action, err
}

func refusalOf(
	err error,
) (
	refusal *HarnessCallError,
) {
	if !errors.As(err, &refusal) || refusal.Status >= http.StatusInternalServerError {
		return nil
	}
	return refusal
}

func sameOutcome(
	first error,
	second error,
) (
	same bool,
) {
	if first == nil || second == nil {
		return first == nil && second == nil
	}
	a, b := refusalOf(first), refusalOf(second)
	return a != nil && b != nil && a.Status == b.Status && a.Code == b.Code
}

func resolveCall(
	action HarnessAction,
	call HarnessAction,
	bound map[string]string,
) (
	resolved HarnessAction,
	err error,
) {
	if call, err = resolveSeed(call, bound); err != nil {
		return HarnessAction{}, fmt.Errorf("call %s: %w", action.ID, err)
	}
	if len(call.Values) > 0 {
		action.Values = call.Values
	}
	if call.FolderID != "" {
		action.FolderID = call.FolderID
	}
	if call.ThreadID != "" {
		action.ThreadID = call.ThreadID
	}
	return action, nil
}

func (s *HarnessSession) setupFor(
	ctx context.Context,
	subject RerunSubject,
	id string,
	space string,
	bound map[string]string,
) error {
	return s.seedAll(ctx, subject.ID, space, subject.Setup[id], bound)
}
