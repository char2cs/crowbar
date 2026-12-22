package redeliver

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
	"github.com/char2cs/crowbar/api/tests/extkit/space"
	"github.com/char2cs/crowbar/api/tests/extkit/tree"
)

const (
	eventSpaceOpened   = "space.opened"
	eventThreadCreate  = "thread.created"
	eventThreadChanged = "thread.changed"
	eventThreadMoved   = "thread.moved"
	eventThreadOpened  = "thread.opened"
	eventFolderDeleted = "folder.deleted"
	eventFsChanged     = "fs.changed"
)

var ErrNoCause = errors.New("extkit: no way to cause the event")

func Redeliver(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
) (
	err error,
) {
	if err = install.EnsureOn(ctx, s, subj); err != nil {
		return fmt.Errorf("redeliver: %w", err)
	}
	for _, event := range subj.Events {
		if eventErr := redeliverRetiring(ctx, s, subj, event); eventErr != nil {
			err = errors.Join(err, fmt.Errorf("redeliver %s: %w", event, eventErr))
		}
	}
	return err
}

func redeliverRetiring(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
	event string,
) (
	err error,
) {
	return retire.Retiring(ctx, s, func() error { return redeliverEvent(ctx, s, subj, event) })
}

func redeliverEvent(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
	event string,
) (
	err error,
) {
	cause, err := causeOf(event)
	if err != nil {
		return err
	}
	clean, err := caused(ctx, s, subj, cause, "")
	if err != nil {
		return fmt.Errorf("clean run: %w", err)
	}
	for _, fact := range fault.WriteFacts() {
		if factErr := redeliverAt(ctx, s, subj, cause, fact, clean); factErr != nil {
			err = errors.Join(err, fmt.Errorf("killed at %s: %w", fact, factErr))
		}
	}
	return err
}

func caused(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
	cause redeliverCause,
	fact string,
) (
	shape map[string]int,
	err error,
) {
	prepared, err := space.SeedSpace(ctx, s, subj)
	if err != nil {
		return nil, err
	}
	known, err := retire.SpaceIDs(ctx, s)
	if err != nil {
		return nil, err
	}
	layout, err := tree.Read(ctx, s, prepared)
	if err != nil {
		return nil, err
	}
	target, _ := layout.FirstOwned(subj.ID)
	keys := newCauseKeys(target)
	fire := func(inner context.Context) error { return cause.fire(inner, s, subj, prepared, keys) }
	if fact == "" {
		if err = fire(ctx); err != nil {
			return nil, err
		}
		return observed(ctx, s, cause, prepared, known)
	}
	killed, err := fault.KillAt(ctx, s, fact, fire)
	if err != nil || !killed {
		return nil, err
	}
	if !cause.opensSpace {
		if err = fire(ctx); err != nil {
			return nil, fmt.Errorf("fire again after the kill: %w", err)
		}
	}
	return observed(ctx, s, cause, prepared, known)
}

func observed(
	ctx context.Context,
	s *session.Session,
	cause redeliverCause,
	prepared string,
	known []string,
) (
	shape map[string]int,
	err error,
) {
	target := prepared
	if cause.opensSpace {
		target, err = openedSince(ctx, s, known)
		if err != nil || target == "" {
			return nil, err
		}
	}
	layout, err := tree.Settled(ctx, s, target)
	if err != nil {
		return nil, err
	}
	return layout.Shape(), layout.Faults()
}

func openedSince(
	ctx context.Context,
	s *session.Session,
	known []string,
) (
	spaceID string,
	err error,
) {
	ids, err := retire.SpaceIDs(ctx, s)
	if err != nil {
		return "", err
	}
	for _, id := range ids {
		if !slices.Contains(known, id) {
			return id, nil
		}
	}
	return "", nil
}

func redeliverAt(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
	cause redeliverCause,
	fact string,
	clean map[string]int,
) error {
	shape, err := caused(ctx, s, subj, cause, fact)
	if err != nil || shape == nil {
		return err
	}
	return tree.MatchShape(shape, clean)
}
