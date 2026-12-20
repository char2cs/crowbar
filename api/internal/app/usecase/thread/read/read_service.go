package read

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/model/threadmapper"
)

type readService struct {
	registry  Registry
	snapshots Snapshots
}

func (s *readService) Get(
	ctx context.Context,
	id string,
) (
	view model.ThreadView,
	err error,
) {
	if err = threadargument.RequireThread(id); err != nil {
		return model.ThreadView{}, fmt.Errorf("thread: get: %w", err)
	}
	record, err := s.registry.Get(ctx, id)
	if err != nil {
		return model.ThreadView{}, fmt.Errorf("thread: get %s: %w", id, err)
	}
	return threadmapper.RecordView(record), nil
}

func (s *readService) List(
	ctx context.Context,
	spaceID string,
) (
	views []model.ThreadView,
	err error,
) {
	if spaceID == "" {
		return nil, fmt.Errorf("thread: list: %w", threadargument.ErrSpaceRequired)
	}
	records, err := s.registry.List(ctx, spaceID)
	if err != nil {
		return nil, fmt.Errorf("thread: list %s: %w", spaceID, err)
	}
	views = make([]model.ThreadView, 0, len(records))
	for _, record := range records {
		views = append(views, threadmapper.RecordView(record))
	}
	return views, nil
}

func (s *readService) Snapshot(
	ctx context.Context,
	id string,
) (
	view model.ThreadView,
	err error,
) {
	if err = threadargument.RequireThread(id); err != nil {
		return model.ThreadView{}, fmt.Errorf("thread: snapshot: %w", err)
	}
	snapshot, err := s.snapshots.Snapshot(ctx, id)
	if err != nil {
		return model.ThreadView{}, fmt.Errorf("thread: snapshot %s: %w", id, err)
	}
	return threadmapper.SnapshotView(snapshot), nil
}

func New(
	registry Registry,
	snapshots Snapshots,
) Read {
	return &readService{registry: registry, snapshots: snapshots}
}
