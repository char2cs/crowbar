package extkit

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tests/extkit/fault"
	"github.com/char2cs/crowbar/api/tests/extkit/install"
	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/retire"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/client"
	"github.com/char2cs/crowbar/api/tests/extkit/space"
	"github.com/char2cs/crowbar/api/tests/extkit/tree"
)

func Rerun(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
) (
	err error,
) {
	if err = install.EnsureOn(ctx, s, subj); err != nil {
		return fmt.Errorf("rerun: %w", err)
	}
	for _, id := range subj.Actions {
		if shellOnly(subj, id) {
			continue
		}
		err = errors.Join(err, retire.Retiring(ctx, s, func() error { return rerunAction(ctx, s, subj, id) }))
	}
	return err
}

func shellOnly(
	r manifest.Subject,
	id string,
) bool {
	_, called := r.Calls[id]
	return slices.Contains(r.Opening, id) && !called
}

func rerunAction(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
	id string,
) (
	err error,
) {
	clean, outcome, err := sameKey(ctx, s, subj, id)
	if err != nil {
		return fmt.Errorf("rerun %s: same key: %w", id, err)
	}
	for _, fact := range fault.WriteFacts() {
		if factErr := afterPartial(ctx, s, subj, id, fact, clean, outcome); factErr != nil {
			err = errors.Join(err, fmt.Errorf("rerun %s: partial at %s: %w", id, fact, factErr))
		}
	}
	return err
}

func sameKey(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
	id string,
) (
	clean map[string]int,
	outcome error,
	err error,
) {
	spaceID, action, err := prepared(ctx, s, subj, id)
	if err != nil {
		return nil, nil, err
	}
	key := space.NewKey()
	first, firstErr := space.FireKeyed(ctx, s, subj, action, key)
	once, err := tree.Settled(ctx, s, spaceID)
	if err != nil {
		return nil, nil, err
	}
	second, secondErr := space.FireKeyed(ctx, s, subj, action, key)
	twice, err := tree.Settled(ctx, s, spaceID)
	if err != nil {
		return nil, nil, err
	}
	if !client.SameOutcome(firstErr, secondErr) || first != second {
		return nil, nil, errors.Join(tree.ErrChanged, firstErr, secondErr)
	}
	return once.Shape(), firstErr, errors.Join(twice.SameShape(once.Shape()), twice.Faults())
}

func afterPartial(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
	id string,
	fact string,
	clean map[string]int,
	outcome error,
) error {
	spaceID, action, err := prepared(ctx, s, subj, id)
	if err != nil {
		return err
	}
	killed, err := fault.KillAt(ctx, s, fact, func(inner context.Context) error {
		_, actErr := space.FireKeyed(inner, s, subj, action, space.NewKey())
		return actErr
	})
	if err != nil || !killed {
		return err
	}
	if _, err = space.FireKeyed(ctx, s, subj, action, space.NewKey()); !client.SameOutcome(err, outcome) {
		return errors.Join(client.ErrCall, fmt.Errorf("re-run: outcome %s differs from the clean run's %s", fmt.Sprint(err), fmt.Sprint(outcome)))
	}
	after, err := tree.Settled(ctx, s, spaceID)
	if err != nil {
		return err
	}
	return errors.Join(after.SameShape(clean), after.Faults())
}

func prepared(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
	id string,
) (
	spaceID string,
	action session.Action,
	err error,
) {
	spaceID, bound, err := space.SeedBound(ctx, s, subj)
	if err != nil {
		return "", session.Action{}, err
	}
	if err = setupFor(ctx, s, subj, id, spaceID, bound); err != nil {
		return "", session.Action{}, err
	}
	action, err = actionFor(ctx, s, subj, id, spaceID, bound)
	return spaceID, action, err
}

func setupFor(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
	id string,
	spaceID string,
	bound map[string]string,
) error {
	return space.SeedAll(ctx, s, subj.ID, spaceID, subj.Setup[id], bound)
}

func actionFor(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
	id string,
	spaceID string,
	bound map[string]string,
) (
	action session.Action,
	err error,
) {
	layout, err := tree.Read(ctx, s, spaceID)
	if err != nil {
		return session.Action{}, err
	}
	folder, thread := layout.FirstOwned(subj.ID)
	action = session.Action{
		ID:       id,
		Values:   subj.Inputs[id],
		Origin:   session.OriginUser,
		SpaceID:  spaceID,
		FolderID: folder,
		ThreadID: thread,
	}
	call, declared := subj.Calls[id]
	if !declared {
		return action, nil
	}
	return space.ResolveCall(action, call, bound)
}
