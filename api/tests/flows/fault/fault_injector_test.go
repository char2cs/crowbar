package fault_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fault"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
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
	injected condition.Fault,
) error {
	*a.calls = append(*a.calls, fmt.Sprintf("engine-error:%s:%d:%d", injected.Op, injected.Status, injected.Times))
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
		fault     condition.Fault
		wantCalls []string
		wantErr   error
	}{
		{name: "kill9", fault: condition.Fault{Kind: condition.FaultKill9, On: "tool.started"}, wantCalls: []string{"kill9:tool.started"}},
		{name: "restart", fault: condition.Fault{Kind: condition.FaultRestart}, wantCalls: []string{"restart:"}},
		{name: "net-drop", fault: condition.Fault{Kind: condition.FaultNetDrop}, wantCalls: []string{"net-drop:"}},
		{name: "corrupt-ledger", fault: condition.Fault{Kind: condition.FaultCorruptLedger, On: "chat-1"}, wantCalls: []string{"corrupt-ledger:chat-1"}},
		{name: "engine-error", fault: condition.Fault{Kind: condition.FaultEngineError, Op: "POST /v0/projects", Status: 503, Times: 2}, wantCalls: []string{"engine-error:POST /v0/projects:503:2"}},
		{name: "engine-error that is incomplete", fault: condition.Fault{Kind: condition.FaultEngineError}, wantErr: condition.ErrBadFaultFields, wantCalls: []string{}},
		{name: "unknown kind", fault: condition.Fault{Kind: "meteor"}, wantErr: condition.ErrUnknownFault, wantCalls: []string{}},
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

	err := injector.Inject(context.Background(), condition.Fault{Kind: condition.FaultNetDrop})

	require.ErrorIs(t, err, fault.ErrNoHandler)
	require.Empty(t, calls)

	err = injector.Inject(context.Background(), condition.Fault{Kind: condition.FaultEngineError, Op: "GET /x", Status: 500, Times: 1})

	require.ErrorIs(t, err, fault.ErrNoHandler)
}
