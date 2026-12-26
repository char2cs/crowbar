package ingest_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/ingest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
	modeldeadletter "github.com/char2cs/crowbar/api/internal/engine/agent/port/deadletter"
)

type deadLetters struct {
	modeldeadletter.Store
}

func (deadLetters) Add(
	context.Context,
	modeldeadletter.Letter,
) error {
	return nil
}

type unrecorded struct {
	ledgerport.Owners
}

func (unrecorded) RunnerStart(
	context.Context,
	string,
) (
	string,
	runner.Started,
	bool,
	error,
) {
	return "", runner.Started{}, false, nil
}

func TestIngestStages_AHookOfAnUnknownRunnerIsDeadLettered(t *testing.T) {
	stages := ingest.NewIngest(
		nil, nil, nil, unrecorded{}, deadLetters{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, "",
		table.NewTable[runnerexit.Exit](), nil, nil, nil, nil,
	)

	_, err := stages.Hook.Hook(t.Context(), "no-runner", "claude", "Stop", []byte(`{}`), model.ChannelAPI)

	require.Error(t, err)
}
