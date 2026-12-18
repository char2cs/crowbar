package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func TestRunnerDividerDivide(t *testing.T) {
	store := newFakeLedger()
	lifecycle.NewRunnerDivider(store).Divide(context.Background(), "t1", ledger.MarkerWarning, "careful")
	require.Equal(t, []ledger.Kind{ledger.KindMarker}, store.kinds())
}
