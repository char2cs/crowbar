package testkit

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync/atomic"
)

const (
	MethodInitialize = "initialize"
	MethodToolsList  = "tools/list"
	MethodToolsCall  = "tools/call"
	relayBuffer      = 16
)

type FakeRelay struct {
	tools      []string
	failing    []string
	out        chan []byte
	closedFlag atomic.Bool
}

func NewFakeRelay(
	tools []string,
	failing []string,
) *FakeRelay {
	return &FakeRelay{tools: tools, failing: failing, out: make(chan []byte, relayBuffer)}
}

func (f *FakeRelay) Send(line []byte) error {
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

func (f *FakeRelay) answer(
	id int,
	method string,
	params json.RawMessage,
) []byte {
	if slices.Contains(f.failing, method) {
		return []byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"error":{"code":-32000,"message":"relay refused"}}`, id))
	}
	switch method {
	case MethodToolsList:
		listed := make([]map[string]string, 0, len(f.tools))
		for _, name := range f.tools {
			listed = append(listed, map[string]string{"name": name})
		}
		return marshalResponse(id, map[string]any{"tools": listed})
	case MethodToolsCall:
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

func (f *FakeRelay) Receive(ctx context.Context) (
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

func (f *FakeRelay) Close() error {
	f.closedFlag.Store(true)
	return nil
}

func (f *FakeRelay) Closed() bool {
	return f.closedFlag.Load()
}
