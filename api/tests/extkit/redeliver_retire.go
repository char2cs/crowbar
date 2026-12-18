package extkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
)

const (
	spacePathFormat    = "/v1/spaces/%s"
	operationsScope    = "operations"
	operationKind      = "operation"
	operationAccepted  = "accepted"
	operationRunning   = "running"
	operationSucceeded = "succeeded"
)

type operationState struct {
	ID    string `json:"id"`
	State string `json:"state"`
}

func (o operationState) open() bool {
	return o.State == operationAccepted || o.State == operationRunning
}

func (s *HarnessSession) retireSpaces(
	ctx context.Context,
	keep []string,
) (
	err error,
) {
	ids, err := s.spaceIDs(ctx)
	if err != nil {
		return fmt.Errorf("retire spaces: %w", err)
	}
	var deletions []string
	for _, id := range ids {
		if slices.Contains(keep, id) {
			continue
		}
		deletion, deleteErr := s.deleteSpace(ctx, id)
		if deleteErr != nil {
			err = errors.Join(err, deleteErr)
			continue
		}
		deletions = append(deletions, deletion)
	}
	return errors.Join(err, s.awaitClosed(ctx, deletions))
}

func (s *HarnessSession) deleteSpace(
	ctx context.Context,
	space string,
) (
	deletion string,
	err error,
) {
	var accepted struct {
		Operation operationState `json:"operation"`
	}
	if err = s.client.Call(ctx, http.MethodDelete, fmt.Sprintf(spacePathFormat, space), nil, &accepted); err != nil {
		return "", fmt.Errorf("delete space %s: %w", space, err)
	}
	return accepted.Operation.ID, nil
}

func (s *HarnessSession) awaitClosed(
	ctx context.Context,
	deletions []string,
) (
	err error,
) {
	if len(deletions) == 0 {
		return nil
	}
	stream, err := s.OpenStream(ctx)
	if err != nil {
		return fmt.Errorf("await space deletion: %w", err)
	}
	defer func() { err = errors.Join(err, stream.Close()) }()
	if err = stream.Subscribe(operationsScope); err != nil {
		return fmt.Errorf("await space deletion: %w", err)
	}
	pending := slices.Clone(deletions)
	for len(pending) > 0 {
		frame, readErr := stream.NextFrame(ctx)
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
	frame HarnessFrame,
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
