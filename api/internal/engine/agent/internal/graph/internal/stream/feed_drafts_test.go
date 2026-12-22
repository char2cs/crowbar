package stream_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/stream"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/intake"
)

type idleDrafts struct {
	intake.Watching
}

func (idleDrafts) Snapshot(
	string,
	ledger.State,
) []session.FeedDelta {
	return []session.FeedDelta{}
}

func TestFeedDrafts_ASnapshotOfAnIdleThreadHasNoDeltas(t *testing.T) {
	tests := []struct {
		name  string
		bound []intake.Watching
	}{
		{name: "bound", bound: []intake.Watching{idleDrafts{}}},
		{name: "not yet bound"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			deltas := stream.NewFeedDrafts(boundWatching(tc.bound)).Snapshot("t1", ledger.State{})

			assert.Empty(t, deltas)
		})
	}
}

func boundWatching(
	bound []intake.Watching,
) (
	watching *late.Late[intake.Watching],
) {
	watching = &late.Late[intake.Watching]{}
	for _, value := range bound {
		watching.Bind(value)
	}
	return watching
}
