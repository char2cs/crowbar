package killwrite

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"time"
)

const (
	spacesPath     = "/v1/spaces"
	treePathFmt    = "/v1/spaces/%s/tree"
	operationsPath = "/v1/operations"
	extensionsPath = "/v1/extensions"
	settlePoll     = 100 * time.Millisecond
	settleTimeout  = 60 * time.Second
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
	if snap.HasSpace(space) {
		var tree struct {
			Folders []Folder    `json:"folders"`
			Threads []Placement `json:"threads"`
		}
		if err = s.send(ctx, http.MethodGet, fmt.Sprintf(treePathFmt, space), nil, &tree); err != nil {
			return Snapshot{}, fmt.Errorf("snapshot: %w", err)
		}
		snap.Folders, snap.Threads = tree.Folders, tree.Threads
		if err = s.send(ctx, http.MethodGet, fmt.Sprintf(threadsPathFmt, space), nil, &snap.Records); err != nil {
			return Snapshot{}, fmt.Errorf("snapshot: %w", err)
		}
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

func (s *session) settled(
	ctx context.Context,
	space string,
) (
	snap Snapshot,
	err error,
) {
	ctx, cancel := context.WithTimeout(ctx, settleTimeout)
	defer cancel()
	previous, err := s.snapshot(ctx, space)
	if err != nil {
		return Snapshot{}, err
	}
	ticker := time.NewTicker(settlePoll)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return Snapshot{}, fmt.Errorf("settle %s: %w: %w", space, ErrStuck, ctx.Err())
		case <-ticker.C:
		}
		if snap, err = s.snapshot(ctx, space); err != nil {
			return Snapshot{}, err
		}
		if !snap.Open() && reflect.DeepEqual(snap, previous) {
			return snap, nil
		}
		previous = snap
	}
}
