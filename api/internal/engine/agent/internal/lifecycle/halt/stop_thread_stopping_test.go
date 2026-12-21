package halt_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
)

func TestStopThreadStop(t *testing.T) {
	ender := &halt.FakeStopEnder{MarkOK: true}
	live := halt.LiveWith(t, []model.Runner{{ID: "r1", CurrentChatID: "t1"}})
	end := halt.NewEnd(halt.NewFakeLedger(), live, ender)
	require.NoError(t, halt.NewStopThread(end, halt.NoInterrupts).Stop(context.Background(), "t1"))
	require.Equal(t, []string{"r1/stopped"}, ender.Retired)
}
