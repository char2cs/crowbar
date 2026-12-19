package spacefix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

type SnapshotSource struct {
	Home snapshot.Home
}

func (s SnapshotSource) Snapshot(
	context.Context,
	home.Home,
) (
	snapshot.Snapshot,
	error,
) {
	return snapshot.Classify(s.Home), nil
}
