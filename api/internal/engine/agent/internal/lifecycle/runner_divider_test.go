package lifecycle_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func TestRunnerDividerDivide(t *testing.T) {
	store := newFakeLedger()
	lifecycle.NewRunnerDivider(store).Divide(context.Background(), "t1", transcript.LedgerMarkerWarning, "careful")
	require.Equal(t, []transcript.AliasLedgerKind{transcript.LedgerKindMarker}, store.kinds())
}
