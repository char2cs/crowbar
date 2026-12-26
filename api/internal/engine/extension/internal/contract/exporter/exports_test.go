package exporter_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/exporter"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
)

type statelessSource struct{}

func (statelessSource) CallState(
	built model.Context,
) callstate.State {
	return callstate.New(idleLease{}, nil, built.Operation)
}

func (statelessSource) PrepareState(
	built model.Context,
) callstate.State {
	return callstate.NewPrepare(idleLease{}, nil, built.Operation)
}

func TestNewServesEveryRoleFromOneInstance(t *testing.T) {
	instance := &fakeInstance{results: []any{witabi.Result[witabi.Unit, string]{}}}
	exports := exporter.New(instance, fixedClock{now: epoch()}, statelessSource{}, idleLease{}, "git", "Demo")

	require.NoError(t, exports.Activate(context.Background(), userContext(t)))
	require.NoError(t, exports.Deactivate(context.Background()))

	require.Equal(t, []string{"activate", "deactivate"}, []string{instance.calls[0].export, instance.calls[1].export})
}
