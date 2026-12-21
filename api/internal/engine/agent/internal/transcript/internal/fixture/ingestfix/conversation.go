package ingestfix

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/draftfix"
)

func BindMain(
	t *testing.T,
	f *IngestFixture,
) {
	t.Helper()
	bound, err := runner.Announce(f.State(t), TestProvider, "main", "", "", nil)
	require.NoError(t, err)
	_, _, err = f.Ledger.Append(t.Context(), draftfix.TestChat, bound...)
	require.NoError(t, err)
}
