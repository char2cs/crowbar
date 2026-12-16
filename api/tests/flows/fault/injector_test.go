package fault_test

import (
	"context"
	"fmt"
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

type recordingArmer struct {
	calls *[]string
}

func (a recordingArmer) Arm(
	_ context.Context,
	fault scenario.Fault,
) error {
	*a.calls = append(*a.calls, fmt.Sprintf("engine-error:%s:%d:%d", fault.Op, fault.Status, fault.Times))
	return nil
}

func newRecordingInjector(
	calls *[]string,
) fault.Injector {
	return fault.NewInjector(
		recordingHandler{name: "kill9", calls: calls},
		recordingHandler{name: "restart", calls: calls},
		recordingHandler{name: "net-drop", calls: calls},
		recordingHandler{name: "corrupt-ledger", calls: calls},
		recordingArmer{calls: calls},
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
		{name: "corrupt-ledger", fault: scenario.Fault{Kind: scenario.FaultCorruptLedger, On: "chat-1"}, wantCalls: []string{"corrupt-ledger:chat-1"}},
		{name: "engine-error", fault: scenario.Fault{Kind: scenario.FaultEngineError, Op: "POST /v0/projects", Status: 503, Times: 2}, wantCalls: []string{"engine-error:POST /v0/projects:503:2"}},
		{name: "engine-error that is incomplete", fault: scenario.Fault{Kind: scenario.FaultEngineError}, wantErr: scenario.ErrBadFaultFields, wantCalls: []string{}},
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
	injector := fault.NewInjector(recordingHandler{name: "kill9", calls: &calls}, nil, nil, nil, nil)

	err := injector.Inject(context.Background(), scenario.Fault{Kind: scenario.FaultNetDrop})

	require.ErrorIs(t, err, fault.ErrNoHandler)
	require.Empty(t, calls)

	err = injector.Inject(context.Background(), scenario.Fault{Kind: scenario.FaultEngineError, Op: "GET /x", Status: 500, Times: 1})

	require.ErrorIs(t, err, fault.ErrNoHandler)
}
