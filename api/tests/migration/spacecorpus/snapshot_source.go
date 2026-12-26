package spacecorpus

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot/classifier"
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
	return classifier.Classify(s.Home), nil
}
