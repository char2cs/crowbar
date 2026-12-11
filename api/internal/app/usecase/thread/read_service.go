package thread

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type readService struct {
	registry  Registry
	snapshots Snapshots
}

func (s *readService) Get(
	ctx context.Context,
	id string,
) (
	thread agent.Thread,
	err error,
) {
	if err = requireThread(id); err != nil {
		return agent.Thread{}, fmt.Errorf("thread: get: %w", err)
	}
	thread, err = s.registry.Get(ctx, id)
	if err != nil {
		return agent.Thread{}, fmt.Errorf("thread: get %s: %w", id, err)
	}
	return thread, nil
}

func (s *readService) List(
	ctx context.Context,
	spaceID string,
) (
	threads []agent.Thread,
	err error,
) {
	if spaceID == "" {
		return nil, fmt.Errorf("thread: list: %w", ErrSpaceRequired)
	}
	threads, err = s.registry.List(ctx, spaceID)
	if err != nil {
		return nil, fmt.Errorf("thread: list %s: %w", spaceID, err)
	}
	return threads, nil
}

func (s *readService) Snapshot(
	ctx context.Context,
	id string,
) (
	snapshot agent.ThreadSnapshot,
	err error,
) {
	if err = requireThread(id); err != nil {
		return agent.ThreadSnapshot{}, fmt.Errorf("thread: snapshot: %w", err)
	}
	snapshot, err = s.snapshots.Snapshot(ctx, id)
	if err != nil {
		return agent.ThreadSnapshot{}, fmt.Errorf("thread: snapshot %s: %w", id, err)
	}
	return snapshot, nil
}
