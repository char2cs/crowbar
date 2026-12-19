package process

import (
	"context"
	"testing"

	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witprocess "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/process"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/require"
)

type childFake struct {
	drops int
	kills int
}

func (child *childFake) Read(
	context.Context,
) (
	result witabi.Result[*witprocess.Chunk, wittypes.Error],
	err error,
) {
	return result, nil
}

func (child *childFake) Wait(
	context.Context,
) (
	result witabi.Result[int32, wittypes.Error],
	err error,
) {
	return result, nil
}

func (child *childFake) Kill(context.Context) (err error) {
	child.kills++
	return nil
}

func (child *childFake) Drop(context.Context) (err error) {
	child.drops++
	return nil
}

type processFake struct {
	child *childFake
}

func (fake processFake) Run(
	context.Context,
	witprocess.Command,
) (
	result witabi.Result[witprocess.Child, wittypes.Error],
	err error,
) {
	return witabi.Result[witprocess.Child, wittypes.Error]{Ok: fake.child}, nil
}

type failedProcess struct{ witprocess.Host }

func (failedProcess) Run(
	context.Context,
	witprocess.Command,
) (
	result witabi.Result[witprocess.Child, wittypes.Error],
	err error,
) {
	return witabi.Result[witprocess.Child, wittypes.Error]{Failed: true}, nil
}

func TestOwnedProcessRun(t *testing.T) {
	tests := []struct {
		name     string
		process  witprocess.Host
		wantLive int
	}{
		{name: "started child is tracked", process: processFake{child: &childFake{}}, wantLive: 1},
		{name: "failed run tracks nothing", process: failedProcess{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := newLedger()
			_, err := Wrap(tt.process, set).Run(context.Background(), witprocess.Command{})
			require.NoError(t, err)
			require.Equal(t, tt.wantLive > 0, set.Held())
		})
	}
}
