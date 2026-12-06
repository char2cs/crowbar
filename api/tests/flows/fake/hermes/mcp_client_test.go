package hermesfake_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	hermesfake "github.com/char2cs/crowbar/api/tests/flows/fake/hermes"
)

const (
	methodInitialize = "initialize"
	methodToolsList  = "tools/list"
	methodToolsCall  = "tools/call"
	relayBuffer      = 16
)

type fakeRelay struct {
	tools      []string
	failing    []string
	out        chan []byte
	closedFlag atomic.Bool
}

func newFakeRelay(
	tools []string,
	failing []string,
) *fakeRelay {
	return &fakeRelay{tools: tools, failing: failing, out: make(chan []byte, relayBuffer)}
}

func (f *fakeRelay) Send(line []byte) error {
	var request struct {
		ID     *int            `json:"id"`
		Method string          `json:"method"`
		Params json.RawMessage `json:"params"`
	}
	if err := json.Unmarshal(line, &request); err != nil {
		return err
	}
	if request.ID == nil {
		return nil
	}
	f.out <- []byte(`{"jsonrpc":"2.0","method":"notifications/progress"}`)
	f.out <- f.answer(*request.ID, request.Method, request.Params)
	return nil
}

func (f *fakeRelay) answer(
	id int,
	method string,
	params json.RawMessage,
) []byte {
	if slices.Contains(f.failing, method) {
		return []byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"error":{"code":-32000,"message":"relay refused"}}`, id))
	}
	switch method {
	case methodToolsList:
		listed := make([]map[string]string, 0, len(f.tools))
		for _, name := range f.tools {
			listed = append(listed, map[string]string{"name": name})
		}
		return marshalResponse(id, map[string]any{"tools": listed})
	case methodToolsCall:
		return marshalResponse(id, map[string]any{"content": []map[string]string{{"type": "text", "text": describeCall(params)}}})
	default:
		return marshalResponse(id, map[string]any{})
	}
}

func describeCall(params json.RawMessage) string {
	var call struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	if err := json.Unmarshal(params, &call); err != nil {
		return err.Error()
	}
	return fmt.Sprintf("called %s %v", call.Name, call.Arguments)
}

func marshalResponse(
	id int,
	result any,
) []byte {
	encoded, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
	if err != nil {
		return nil
	}
	return encoded
}

func (f *fakeRelay) Receive(ctx context.Context) (
	line []byte,
	err error,
) {
	select {
	case line = <-f.out:
		return line, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (f *fakeRelay) Close() error {
	f.closedFlag.Store(true)
	return nil
}

func TestRelayListsToolsAndSkipsFramesThatAreNotItsAnswer(t *testing.T) {
	r := newRig(t, basicScript)
	session := r.client.create("crw_git")

	names, err := r.gateway.ListTools(t.Context(), session, "crw_git")

	require.NoError(t, err)
	require.Equal(t, []string{"get_review_scope", "set_chat_title"}, names)
}

func TestRelayFailuresSurfaceAsErrMCPFailure(t *testing.T) {
	tests := []struct {
		name    string
		failing []string
	}{
		{name: "initialize refused", failing: []string{methodInitialize}},
		{name: "tools list refused", failing: []string{methodToolsList}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, basicScript)
			r.relays.failing = tc.failing
			session := r.client.create("crw_git")

			_, err := r.gateway.ListTools(t.Context(), session, "crw_git")

			require.ErrorIs(t, err, hermesfake.ErrMCPFailure)
		})
	}
}
