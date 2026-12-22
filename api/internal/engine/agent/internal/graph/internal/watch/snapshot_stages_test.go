package watch_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/watch"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

type oneRecord struct{}

func (oneRecord) Get(
	_ context.Context,
	threadID string,
) (
	record.Record,
	error,
) {
	return record.Record{ID: threadID}, nil
}

func (oneRecord) View(
	_ context.Context,
	chatID string,
	fn func(modelledger.State) error,
) error {
	return fn(modelledger.State{ChatID: chatID})
}

type untouched struct{}

func (untouched) Touch(
	context.Context,
	string,
) {
}

func TestSnapshotStage_AThreadSnapshotCarriesItsRecord(t *testing.T) {
	stages := watch.NewSnapshotStages(
		1, oneRecord{}, oneRecord{}, progress.NewPhases(untouched{}), idleWatcher(t),
		table.NewTable[runnerexit.Exit](), binding.NewAttached[*spawn.AliasDescriptor](),
		func(snapshot.Announcement) {},
	)

	got, err := stages.Threads.Get(t.Context(), "t1")

	require.NoError(t, err)
	assert.Equal(t, "t1", got.Record.ID)
}
