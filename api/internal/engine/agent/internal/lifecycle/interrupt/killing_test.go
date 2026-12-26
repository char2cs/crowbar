package interrupt_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/interrupt"
)

func TestKillThreadKill(t *testing.T) {
	ender := &interrupt.FakeStopEnder{MarkOK: true}
	live := interrupt.LiveWith(t, []model.Runner{{ID: "r1", CurrentChatID: "t1"}})
	end := interrupt.NewStopEnd(interrupt.NewFakeLedger(), live, ender)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	require.NoError(t, interrupt.NewKillThread(end.End).Kill(ctx, "t1"))
	require.Equal(t, []string{"r1/stopped"}, ender.Retired)
}
