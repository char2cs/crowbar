package wacogo

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type failedProcess struct{ Process }

func (failedProcess) Run(
	context.Context,
	ProcessCommand,
) (
	result Result[ProcessChild, Error],
	err error,
) {
	return Result[ProcessChild, Error]{Failed: true}, nil
}

func TestOwnedProcessRun(t *testing.T) {
	tests := []struct {
		name     string
		process  Process
		wantLive int
	}{
		{name: "started child is tracked", process: processFake{child: &childFake{}}, wantLive: 1},
		{name: "failed run tracks nothing", process: failedProcess{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := newHandleSet()
			_, err := set.wrap(Imports{Process: tt.process}).Process.Run(context.Background(), ProcessCommand{})
			require.NoError(t, err)
			require.Len(t, set.live, tt.wantLive)
		})
	}
}
