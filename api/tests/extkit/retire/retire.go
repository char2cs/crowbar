package retire

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/space"
	"github.com/char2cs/crowbar/api/tests/extkit/stream"
)

const (
	spacePathFormat    = "/v1/spaces/%s"
	operationsScope    = "operations"
	operationKind      = "operation"
	operationAccepted  = "accepted"
	operationRunning   = "running"
	operationSucceeded = "succeeded"
)

func retireSpaces(
	ctx context.Context,
	s *session.Session,
	keep []string,
) (
	err error,
) {
	ids, err := SpaceIDs(ctx, s)
	if err != nil {
		return fmt.Errorf("retire spaces: %w", err)
	}
	var deletions []string
	for _, id := range ids {
		if slices.Contains(keep, id) {
			continue
		}
		deletion, deleteErr := deleteSpace(ctx, s, id)
		if deleteErr != nil {
			err = errors.Join(err, deleteErr)
			continue
		}
		deletions = append(deletions, deletion)
	}
	return errors.Join(err, awaitClosed(ctx, s, deletions))
}

func deleteSpace(
	ctx context.Context,
	s *session.Session,
	spaceID string,
) (
	deletion string,
	err error,
) {
	var accepted struct {
		Operation operationState `json:"operation"`
	}
	if err = s.Client().Call(ctx, http.MethodDelete, fmt.Sprintf(spacePathFormat, spaceID), nil, &accepted); err != nil {
		return "", fmt.Errorf("delete space %s: %w", spaceID, err)
	}
	return accepted.Operation.ID, nil
}

func awaitClosed(
	ctx context.Context,
	s *session.Session,
	deletions []string,
) (
	err error,
) {
	if len(deletions) == 0 {
		return nil
	}
	feed, err := stream.OpenStream(ctx, s)
	if err != nil {
		return fmt.Errorf("await space deletion: %w", err)
	}
	defer func() { err = errors.Join(err, feed.Close()) }()
	if err = feed.Subscribe(operationsScope); err != nil {
		return fmt.Errorf("await space deletion: %w", err)
	}
	pending := slices.Clone(deletions)
	for len(pending) > 0 {
		frame, readErr := feed.NextFrame(ctx)
		if readErr != nil {
			return errors.Join(err, fmt.Errorf("await space deletion: %w", readErr))
		}
		ended, settled, parseErr := settledDeletion(frame, pending)
		if parseErr != nil {
			return errors.Join(err, parseErr)
		}
		if !settled {
			continue
		}
		pending = slices.DeleteFunc(pending, func(id string) bool { return id == ended.ID })
		if ended.State != operationSucceeded {
			err = errors.Join(err, fmt.Errorf("space deletion %s ended %s", ended.ID, ended.State))
		}
	}
	return err
}

func settledDeletion(
	frame stream.Frame,
	pending []string,
) (
	ended operationState,
	settled bool,
	err error,
) {
	if frame.Kind != operationKind {
		return operationState{}, false, nil
	}
	var held struct {
		ID   string         `json:"id"`
		Gone bool           `json:"gone"`
		Data operationState `json:"data"`
	}
	if err = json.Unmarshal(frame.Raw, &held); err != nil {
		return operationState{}, false, fmt.Errorf("await space deletion: operation frame: %w", err)
	}
	if !slices.Contains(pending, held.ID) {
		return operationState{}, false, nil
	}
	if held.Gone {
		return operationState{ID: held.ID, State: operationSucceeded}, true, nil
	}
	if held.Data.open() {
		return operationState{}, false, nil
	}
	return operationState{ID: held.ID, State: held.Data.State}, true, nil
}

func SpaceIDs(
	ctx context.Context,
	s *session.Session,
) (
	ids []string,
	err error,
) {
	var listed []struct {
		ID string `json:"id"`
	}
	if err = s.Client().Call(ctx, http.MethodGet, space.SpacesPath, nil, &listed); err != nil {
		return nil, fmt.Errorf("list spaces: %w", err)
	}
	for _, spaceID := range listed {
		ids = append(ids, spaceID.ID)
	}
	return ids, nil
}

func Retiring(
	ctx context.Context,
	s *session.Session,
	run func() error,
) (
	err error,
) {
	keep, err := SpaceIDs(ctx, s)
	if err != nil {
		return err
	}
	err = run()
	return errors.Join(err, retireSpaces(ctx, s, keep))
}
