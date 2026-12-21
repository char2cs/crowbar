package halt_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
)

func TestStopThreadStop(t *testing.T) {
	ender := &haltfix.FakeStopEnder{MarkOK: true}
	live := resumefix.LiveWith(t, []model.Runner{{ID: "r1", CurrentChatID: "t1"}})
	end := haltfix.NewStopEnd(preparefix.NewFakeLedger(), live, ender)
	require.NoError(t, halt.NewStopThread(end, fakeStopInterrupts{}).Stop(context.Background(), "t1"))
	require.Equal(t, []string{"r1/stopped"}, ender.Retired)
}
