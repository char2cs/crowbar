package apihttp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/httpclient"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcwire"
)

var errApidriverHTTPNotification = errors.New("apidriver: http delivery has no notifications")

var errApidriverHTTPServerRequest = errors.New("apidriver: http delivery has no server requests to refuse")

type apidriverHTTPWire struct {
	client *httpclient.HTTPDriverClient
	frames chan jsonrpcwire.JSONRPCFrame
	done   chan struct{}
	halt   sync.Once
}

func newApidriverHTTPWire(client *httpclient.HTTPDriverClient) (wire *apidriverHTTPWire) {
	wire = &apidriverHTTPWire{
		client: client,
		frames: make(chan jsonrpcwire.JSONRPCFrame, apiclient.ApidriverEventBuffer),
		done:   make(chan struct{}),
	}
	go wire.forward()
	return wire
}

func (w *apidriverHTTPWire) forward() {
	defer close(w.frames)
	for frame := range w.client.Frames() {
		if frame.Err != nil {
			slog.Warn("apidriver: stream frame dropped", "err", frame.Err)
			continue
		}
		select {
		case w.frames <- jsonrpcwire.JSONRPCFrame{Method: frame.Method, Params: frame.Params}:
		case <-w.done:
			return
		}
	}
}

func (w *apidriverHTTPWire) Call(
	ctx context.Context,
	name string,
	params any,
) (
	json.RawMessage,
	error,
) {
	raw, err := json.Marshal(params)
	if err != nil {
		return nil, fmt.Errorf("apidriver: encode %s: %w", name, err)
	}
	return w.client.Call(ctx, name, raw)
}

func (*apidriverHTTPWire) Notify(
	string,
	any,
) error {
	return errApidriverHTTPNotification
}

func (w *apidriverHTTPWire) Reply(
	id json.RawMessage,
	result json.RawMessage,
) error {
	var ask struct{ Request, ID string }
	if err := json.Unmarshal(id, &ask); err != nil {
		return fmt.Errorf("apidriver: ask id: %w", err)
	}
	ctx, release := w.bound()
	defer release()
	return w.client.Reply(ctx, ask.Request, ask.ID, result)
}

func (*apidriverHTTPWire) ReplyError(
	json.RawMessage,
	int,
	string,
) error {
	return errApidriverHTTPServerRequest
}

func (w *apidriverHTTPWire) Frames() <-chan jsonrpcwire.JSONRPCFrame { return w.frames }

func (*apidriverHTTPWire) Overflowed() bool { return false }

func (w *apidriverHTTPWire) Close() error {
	w.halt.Do(func() { close(w.done) })
	return w.client.Close()
}

func (w *apidriverHTTPWire) bound() (
	context.Context,
	context.CancelFunc,
) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		select {
		case <-w.done:
			cancel()
		case <-ctx.Done():
		}
	}()
	return ctx, cancel
}
