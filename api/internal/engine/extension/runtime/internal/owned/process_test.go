package owned

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/stretchr/testify/require"
)

type childFake struct {
	drops int
	kills int
}

func (child *childFake) Read(
	context.Context,
) (
	result wit.Result[*wit.ProcessChunk, wit.Error],
	err error,
) {
	return result, nil
}

func (child *childFake) Wait(
	context.Context,
) (
	result wit.Result[int32, wit.Error],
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
	wit.ProcessCommand,
) (
	result wit.Result[wit.ProcessChild, wit.Error],
	err error,
) {
	return wit.Result[wit.ProcessChild, wit.Error]{Ok: fake.child}, nil
}

type failedProcess struct{ wit.Process }

func (failedProcess) Run(
	context.Context,
	wit.ProcessCommand,
) (
	result wit.Result[wit.ProcessChild, wit.Error],
	err error,
) {
	return wit.Result[wit.ProcessChild, wit.Error]{Failed: true}, nil
}

func TestOwnedProcessRun(t *testing.T) {
	tests := []struct {
		name     string
		process  wit.Process
		wantLive int
	}{
		{name: "started child is tracked", process: processFake{child: &childFake{}}, wantLive: 1},
		{name: "failed run tracks nothing", process: failedProcess{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := New()
			_, err := set.Wrap(wit.Imports{Process: tt.process}).Process.Run(context.Background(), wit.ProcessCommand{})
			require.NoError(t, err)
			require.Equal(t, tt.wantLive > 0, set.Held())
		})
	}
}
