package interrupt_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/interrupt"
)

func TestKillThreadKill(t *testing.T) {
	ender := &haltfix.FakeStopEnder{MarkOK: true}
	live := resumefix.LiveWith(t, []model.Runner{{ID: "r1", CurrentChatID: "t1"}})
	end := haltfix.NewStopEnd(preparefix.NewFakeLedger(), live, ender)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	require.NoError(t, interrupt.NewKillThread(end).Kill(ctx, "t1"))
	require.Equal(t, []string{"r1/stopped"}, ender.Retired)
}
