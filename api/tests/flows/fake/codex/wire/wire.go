package wire

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sync"
)

const lineBreak = '\n'

type Wire struct {
	mu    sync.Mutex
	out   io.Writer
	calls *calls
}

func NewWire(
	out io.Writer,
) *Wire {
	return &Wire{out: out, calls: newCalls()}
}

func (w *Wire) Notify(
	method string,
	params any,
) error {
	raw, err := json.Marshal(params)
	if err != nil {
		return fmt.Errorf("notify %s: %w", method, err)
	}
	return w.Send(Frame{Method: method, Params: raw})
}

func (w *Wire) Reply(
	id json.RawMessage,
	result any,
) error {
	raw, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("reply: %w", err)
	}
	return w.Send(Frame{ID: id, Result: raw})
}

func (w *Wire) Refuse(
	id json.RawMessage,
	code int,
	message string,
) error {
	raw, err := json.Marshal(map[string]any{"code": code, "message": message})
	if err != nil {
		return fmt.Errorf("refuse: %w", err)
	}
	return w.Send(Frame{ID: id, Error: raw})
}

func (w *Wire) Raw(
	line string,
) error {
	return w.write([]byte(line + string(lineBreak)))
}

func (w *Wire) Call(
	ctx context.Context,
	method string,
	params any,
) (
	result json.RawMessage,
	err error,
) {
	id, answer := w.calls.reserve()
	if err = w.request(id, method, params); err != nil {
		w.calls.release(id)
		return nil, err
	}
	select {
	case result = <-answer:
		return result, nil
	case <-ctx.Done():
		w.calls.release(id)
		return nil, fmt.Errorf("await %s: %w", method, context.Cause(ctx))
	}
}

func (w *Wire) Answer(
	response Frame,
) {
	var id int64
	if err := json.Unmarshal(response.ID, &id); err != nil {
		return
	}
	w.calls.resolve(id, response.Result)
}

func (w *Wire) request(
	id int64,
	method string,
	params any,
) error {
	rawID, err := json.Marshal(id)
	if err != nil {
		return fmt.Errorf("request %s: %w", method, err)
	}
	rawParams, err := json.Marshal(params)
	if err != nil {
		return fmt.Errorf("request %s: %w", method, err)
	}
	return w.Send(Frame{ID: rawID, Method: method, Params: rawParams})
}

func (w *Wire) Send(
	message Frame,
) error {
	message.JSONRPC = jsonRPCVersion
	line, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("send frame: %w", err)
	}
	return w.write(append(line, lineBreak))
}

func (w *Wire) write(
	line []byte,
) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, err := w.out.Write(line); err != nil {
		return fmt.Errorf("write frame: %w", err)
	}
	return nil
}
