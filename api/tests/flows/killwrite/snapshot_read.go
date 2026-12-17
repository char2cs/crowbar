package killwrite

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
)

const (
	spacesPath     = "/v1/spaces"
	treePathFmt    = "/v1/spaces/%s/tree"
	operationsPath = "/v1/operations"
	extensionsPath = "/v1/extensions"
)

func (s *session) snapshot(
	ctx context.Context,
	space string,
) (
	snap Snapshot,
	err error,
) {
	var spaces []struct {
		ID string `json:"id"`
	}
	if err = s.send(ctx, http.MethodGet, spacesPath, nil, &spaces); err != nil {
		return Snapshot{}, fmt.Errorf("snapshot: %w", err)
	}
	for _, listed := range spaces {
		snap.Spaces = append(snap.Spaces, listed.ID)
	}
	if err = s.readSpace(ctx, space, &snap); err != nil {
		return Snapshot{}, err
	}
	if err = s.send(ctx, http.MethodGet, operationsPath, nil, &snap.Operations); err != nil {
		return Snapshot{}, fmt.Errorf("snapshot: %w", err)
	}
	var installed struct {
		Extensions []Extension `json:"extensions"`
	}
	if err = s.send(ctx, http.MethodGet, extensionsPath, nil, &installed); err != nil {
		return Snapshot{}, fmt.Errorf("snapshot: %w", err)
	}
	snap.Extensions = installed.Extensions
	return snap, nil
}

func (s *session) readSpace(
	ctx context.Context,
	space string,
	snap *Snapshot,
) (
	err error,
) {
	if !snap.HasSpace(space) {
		return nil
	}
	var tree struct {
		Folders []Folder    `json:"folders"`
		Threads []Placement `json:"threads"`
	}
	if err = s.send(ctx, http.MethodGet, fmt.Sprintf(treePathFmt, space), nil, &tree); err != nil {
		return fmt.Errorf("snapshot: %w", err)
	}
	snap.Folders, snap.Threads = tree.Folders, tree.Threads
	if err = s.send(ctx, http.MethodGet, fmt.Sprintf(threadsPathFmt, space), nil, &snap.Records); err != nil {
		return fmt.Errorf("snapshot: %w", err)
	}
	return nil
}

func (s *session) settled(
	ctx context.Context,
	space string,
) (
	snap Snapshot,
	err error,
) {
	var previous Snapshot
	seen := false
	err = Until(ctx, func(
		ctx context.Context,
	) (
		bool,
		error,
	) {
		current, err := s.snapshot(ctx, space)
		if err != nil {
			return false, err
		}
		settled := seen && !current.Open() && reflect.DeepEqual(current, previous)
		previous, seen, snap = current, true, current
		return settled, nil
	})
	if errors.Is(err, context.DeadlineExceeded) {
		return Snapshot{}, fmt.Errorf("settle %s: %w: %w", space, ErrStuck, err)
	}
	if err != nil {
		return Snapshot{}, err
	}
	return snap, nil
}
