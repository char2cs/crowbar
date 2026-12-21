package workdir_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/workdir"
)

func TestRunnerDividerDivide(t *testing.T) {
	store := preparefix.NewFakeLedger()
	workdir.NewRunnerDivider(store).Divide(context.Background(), "t1", session.MarkerWarning, "careful")
	require.Equal(t, []ledger.Kind{ledger.KindMarker}, store.Kinds())
}
