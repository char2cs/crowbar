package session

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"
)

const (
	SpacesPath     = "/v1/spaces"
	treePathFmt    = "/v1/spaces/%s/tree"
	operationsPath = "/v1/operations"
	ExtensionsPath = "/v1/extensions"
	ThreadsPathFmt = "/v1/spaces/%s/threads"
)

func (s *Session) Snapshot(
	ctx context.Context,
	space string,
) (
	snap snapshot.Snapshot,
	err error,
) {
	var spaces []struct {
		ID string `json:"id"`
	}
	if err = s.Send(ctx, http.MethodGet, SpacesPath, nil, &spaces); err != nil {
		return snapshot.Snapshot{}, fmt.Errorf("snapshot: %w", err)
	}
	for _, listed := range spaces {
		snap.Spaces = append(snap.Spaces, listed.ID)
	}
	if err = s.readSpace(ctx, space, &snap); err != nil {
		return snapshot.Snapshot{}, err
	}
	if err = s.Send(ctx, http.MethodGet, operationsPath, nil, &snap.Operations); err != nil {
		return snapshot.Snapshot{}, fmt.Errorf("snapshot: %w", err)
	}
	var installed struct {
		Extensions []snapshot.Extension `json:"extensions"`
	}
	if err = s.Send(ctx, http.MethodGet, ExtensionsPath, nil, &installed); err != nil {
		return snapshot.Snapshot{}, fmt.Errorf("snapshot: %w", err)
	}
	snap.Extensions = installed.Extensions
	return snap, nil
}

func (s *Session) readSpace(
	ctx context.Context,
	space string,
	snap *snapshot.Snapshot,
) (
	err error,
) {
	if !snap.HasSpace(space) {
		return nil
	}
	var tree struct {
		Folders []snapshot.Folder    `json:"folders"`
		Threads []snapshot.Placement `json:"threads"`
	}
	if err = s.Send(ctx, http.MethodGet, fmt.Sprintf(treePathFmt, space), nil, &tree); err != nil {
		return fmt.Errorf("snapshot: %w", err)
	}
	snap.Folders, snap.Threads = tree.Folders, tree.Threads
	if err = s.Send(ctx, http.MethodGet, fmt.Sprintf(ThreadsPathFmt, space), nil, &snap.Records); err != nil {
		return fmt.Errorf("snapshot: %w", err)
	}
	return nil
}

func (s *Session) Settled(
	ctx context.Context,
	space string,
) (
	snap snapshot.Snapshot,
	err error,
) {
	var previous snapshot.Snapshot
	seen := false
	err = Until(ctx, func(
		ctx context.Context,
	) (
		bool,
		error,
	) {
		current, err := s.Snapshot(ctx, space)
		if err != nil {
			return false, err
		}
		settled := seen && !current.Open() && reflect.DeepEqual(current, previous)
		previous, seen, snap = current, true, current
		return settled, nil
	})
	if errors.Is(err, context.DeadlineExceeded) {
		return snapshot.Snapshot{}, fmt.Errorf("settle %s: %w: %w", space, snapshot.ErrStuck, err)
	}
	if err != nil {
		return snapshot.Snapshot{}, err
	}
	return snap, nil
}
