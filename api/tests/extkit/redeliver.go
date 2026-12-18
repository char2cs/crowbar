package extkit

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
)

const (
	eventSpaceOpened   = "space.opened"
	eventThreadCreate  = "thread.created"
	eventThreadChanged = "thread.changed"
	eventThreadMoved   = "thread.moved"
	eventThreadOpened  = "thread.opened"
	eventFolderDeleted = "folder.deleted"
	eventFsChanged     = "fs.changed"
	threadsPathFormat  = "/v1/spaces/%s/threads"
	folderKey          = "folder"
	promptKey          = "prompt"
)

var ErrNoCause = errors.New("extkit: no way to cause the event")

func (s *HarnessSession) spaceIDs(
	ctx context.Context,
) (
	ids []string,
	err error,
) {
	var listed []struct {
		ID string `json:"id"`
	}
	if err = s.client.Call(ctx, http.MethodGet, spacesPath, nil, &listed); err != nil {
		return nil, fmt.Errorf("list spaces: %w", err)
	}
	for _, space := range listed {
		ids = append(ids, space.ID)
	}
	return ids, nil
}

func (s *HarnessSession) Redeliver(
	ctx context.Context,
	subject RerunSubject,
) (
	err error,
) {
	if err = s.ensureOn(ctx, subject); err != nil {
		return fmt.Errorf("redeliver: %w", err)
	}
	for _, event := range subject.Events {
		if eventErr := s.redeliverRetiring(ctx, subject, event); eventErr != nil {
			err = errors.Join(err, fmt.Errorf("redeliver %s: %w", event, eventErr))
		}
	}
	return err
}

func (s *HarnessSession) redeliverRetiring(
	ctx context.Context,
	subject RerunSubject,
	event string,
) (
	err error,
) {
	return s.retiring(ctx, func() error { return s.redeliverEvent(ctx, subject, event) })
}

func (s *HarnessSession) retiring(
	ctx context.Context,
	run func() error,
) (
	err error,
) {
	keep, err := s.spaceIDs(ctx)
	if err != nil {
		return err
	}
	err = run()
	return errors.Join(err, s.retireSpaces(ctx, keep))
}

func (s *HarnessSession) redeliverEvent(
	ctx context.Context,
	subject RerunSubject,
	event string,
) (
	err error,
) {
	cause, err := causeOf(event)
	if err != nil {
		return err
	}
	clean, err := s.caused(ctx, subject, cause, "")
	if err != nil {
		return fmt.Errorf("clean run: %w", err)
	}
	for _, fact := range writeFacts() {
		if factErr := s.redeliverAt(ctx, subject, cause, fact, clean); factErr != nil {
			err = errors.Join(err, fmt.Errorf("killed at %s: %w", fact, factErr))
		}
	}
	return err
}

func (s *HarnessSession) caused(
	ctx context.Context,
	subject RerunSubject,
	cause redeliverCause,
	fact string,
) (
	shape map[string]int,
	err error,
) {
	prepared, err := s.seedSpace(ctx, subject)
	if err != nil {
		return nil, err
	}
	known, err := s.spaceIDs(ctx)
	if err != nil {
		return nil, err
	}
	tree, err := s.tree(ctx, prepared)
	if err != nil {
		return nil, err
	}
	target, _ := tree.firstOwned(subject.ID)
	keys := newCauseKeys(target)
	fire := func(inner context.Context) error { return cause.fire(inner, s, subject, prepared, keys) }
	if fact == "" {
		if err = fire(ctx); err != nil {
			return nil, err
		}
		return s.observed(ctx, cause, prepared, known)
	}
	killed, err := s.killAt(ctx, fact, fire)
	if err != nil || !killed {
		return nil, err
	}
	if !cause.opensSpace {
		if err = fire(ctx); err != nil {
			return nil, fmt.Errorf("fire again after the kill: %w", err)
		}
	}
	return s.observed(ctx, cause, prepared, known)
}

func (s *HarnessSession) observed(
	ctx context.Context,
	cause redeliverCause,
	prepared string,
	known []string,
) (
	shape map[string]int,
	err error,
) {
	target := prepared
	if cause.opensSpace {
		target, err = s.openedSince(ctx, known)
		if err != nil || target == "" {
			return nil, err
		}
	}
	tree, err := s.settled(ctx, target)
	if err != nil {
		return nil, err
	}
	return tree.shape(), tree.faults()
}

func (s *HarnessSession) openedSince(
	ctx context.Context,
	known []string,
) (
	space string,
	err error,
) {
	ids, err := s.spaceIDs(ctx)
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

func (s *HarnessSession) redeliverAt(
	ctx context.Context,
	subject RerunSubject,
	cause redeliverCause,
	fact string,
	clean map[string]int,
) error {
	shape, err := s.caused(ctx, subject, cause, fact)
	if err != nil || shape == nil {
		return err
	}
	return matchShape(shape, clean)
}
