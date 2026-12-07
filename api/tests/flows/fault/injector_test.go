package fault_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fault"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

type recordingHandler struct {
	name  string
	calls *[]string
}

func (h recordingHandler) Inject(
	_ context.Context,
	on string,
) error {
	*h.calls = append(*h.calls, h.name+":"+on)
	return nil
}

func newRecordingInjector(
	calls *[]string,
) fault.Injector {
	return fault.NewInjector(
		recordingHandler{name: "kill9", calls: calls},
		recordingHandler{name: "restart", calls: calls},
		recordingHandler{name: "net-drop", calls: calls},
	)
}

func TestInjectorInject(t *testing.T) {
	cases := []struct {
		name      string
		fault     scenario.Fault
		wantCalls []string
		wantErr   error
	}{
		{name: "kill9", fault: scenario.Fault{Kind: scenario.FaultKill9, On: "tool.started"}, wantCalls: []string{"kill9:tool.started"}},
		{name: "restart", fault: scenario.Fault{Kind: scenario.FaultRestart}, wantCalls: []string{"restart:"}},
		{name: "net-drop", fault: scenario.Fault{Kind: scenario.FaultNetDrop}, wantCalls: []string{"net-drop:"}},
		{name: "unknown kind", fault: scenario.Fault{Kind: "meteor"}, wantErr: scenario.ErrUnknownFault, wantCalls: []string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := []string{}

			err := newRecordingInjector(&calls).Inject(context.Background(), tc.fault)

			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.wantCalls, calls)
		})
	}
}

func TestInjectorWithoutAHandler(t *testing.T) {
	calls := []string{}
	injector := fault.NewInjector(recordingHandler{name: "kill9", calls: &calls}, nil, nil)

	err := injector.Inject(context.Background(), scenario.Fault{Kind: scenario.FaultNetDrop})

	require.ErrorIs(t, err, fault.ErrNoHandler)
	require.Empty(t, calls)
}
