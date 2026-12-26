package relocate_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/relocate"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/capcall"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

func compactStages() relocate.CompactStages {
	return relocate.NewCompactStages(
		func(
			context.Context,
			string,
		) (
			capcall.CapabilitiesView,
			error,
		) {
			return capcall.CapabilitiesView{}, problem.ErrNotFound
		},
		&memoryLedger{}, table.NewTable[runnerexit.Exit](),
		registry.NewConns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]](), nil,
	)
}

func TestCompactStages_CompactingAThreadThatDoesNotExistFails(t *testing.T) {
	err := compactStages().Compact.Compact(t.Context(), "gone")

	require.Error(t, err)
}

func TestCompactStages_StoppingAShellThatIsNotRunningIsRefused(t *testing.T) {
	err := compactStages().Shellstop.Stop(t.Context(), "t1", "sh-1")

	require.ErrorIs(t, err, problem.ErrConflict)
}
