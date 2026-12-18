package extkit

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"
)

const (
	spacePathFormat   = "/v1/spaces/%s"
	operationsPath    = "/v1/operations"
	retireInterval    = 100 * time.Millisecond
	operationAccepted = "accepted"
	operationRunning  = "running"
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
) error {
	ticker := time.NewTicker(retireInterval)
	defer ticker.Stop()
	for len(deletions) > 0 {
		var listed []operationState
		if err := s.client.Call(ctx, http.MethodGet, operationsPath, nil, &listed); err != nil {
			return fmt.Errorf("await space deletion: %w", err)
		}
		deletions = slices.DeleteFunc(deletions, func(id string) bool {
			return !slices.ContainsFunc(listed, func(held operationState) bool {
				return held.ID == id && held.open()
			})
		})
		if len(deletions) == 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("await space deletion: %w", ctx.Err())
		case <-ticker.C:
		}
	}
	return nil
}
