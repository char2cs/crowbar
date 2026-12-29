package runner_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

func TestSwitchStages_SwitchingAThreadThatDoesNotExistFails(t *testing.T) {
	stages := runner.NewSwitchStages(
		&memoryLedger{}, nil, table.NewTable[runnerexit.Exit](),
		lease.NewHolds(exclusion.NewLocks(), exclusion.NewParks()), progress.NewPhases(untouched{}),
		nil, nil, nil, nil, nil, nil, nil,
		func(
			context.Context,
			string,
			string,
		) error {
			return problem.ErrNotFound
		},
		nil, liveRecords{},
	)

	_, err := stages.Provider.Switch(t.Context(), "gone", "claude", "chat")

	require.ErrorIs(t, err, problem.ErrNotFound)
}

type liveRecords struct{}

func (liveRecords) Get(
	_ context.Context,
	id string,
) (
	record.Record,
	error,
) {
	return record.Record{ID: id}, nil
}
