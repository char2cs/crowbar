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

var errHTTPNotification = errors.New("apidriver: http delivery has no notifications")

var errHTTPServerRequest = errors.New("apidriver: http delivery has no server requests to refuse")

type httpWire struct {
	client *httpclient.Client
	frames chan jsonrpcwire.Frame
	done   chan struct{}
	halt   sync.Once
}

func newHTTPWire(client *httpclient.Client) (wire *httpWire) {
	wire = &httpWire{
		client: client,
		frames: make(chan jsonrpcwire.Frame, apiclient.EventBuffer),
		done:   make(chan struct{}),
	}
	go wire.forward()
	return wire
}

func (w *httpWire) forward() {
	defer close(w.frames)
	for frame := range w.client.Frames() {
		if frame.Err != nil {
			slog.Warn("apidriver: stream frame dropped", "err", frame.Err)
			continue
		}
		select {
		case w.frames <- jsonrpcwire.Frame{Method: frame.Method, Params: frame.Params}:
		case <-w.done:
			return
		}
	}
}

func (w *httpWire) Call(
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

func (*httpWire) Notify(
	string,
	any,
) error {
	return errHTTPNotification
}

func (w *httpWire) Reply(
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

func (*httpWire) ReplyError(
	json.RawMessage,
	int,
	string,
) error {
	return errHTTPServerRequest
}

func (w *httpWire) Frames() <-chan jsonrpcwire.Frame { return w.frames }

func (*httpWire) Overflowed() bool { return false }

func (w *httpWire) Close() error {
	w.halt.Do(func() { close(w.done) })
	return w.client.Close()
}

func (w *httpWire) bound() (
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
