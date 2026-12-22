package runner_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

type injectionRecords struct{}

func (injectionRecords) Record(
	string,
	...string,
) {
}

func (injectionRecords) Forget(
	string,
) {
}

func TestRunnerStages_ExitingARunnerRemovesItFromTheTable(t *testing.T) {
	live := table.NewTable[runnerexit.Exit]()
	require.NoError(t, live.Add(model.Runner{ID: "r1", ProviderID: "claude", CurrentChatID: "t1"}))
	stages := runner.NewRunner(
		&exitingIngest{}, &memoryLedger{}, live,
		registry.NewConns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]](), nil, presence.NewSurfaces(),
		exclusion.NewLocks(), nil, injectionRecords{}, func(string) {}, untouched{},
	)

	stages.Exits.EndUnheld(t.Context(), "r1")

	_, found := live.ByRunner("r1")
	assert.False(t, found)
}
