package jsonrpcconn

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcwire"
)

const (
	jsonrpcVersion     = "2.0"
	jsonrpcCallTimeout = 60 * time.Second
)

var errJSONRPCClosed = errors.New("jsonrpc: connection closed")

type JSONRPCConn struct {
	transport jsonrpcwire.JSONRPCTransport
	writeMu   sync.Mutex
	nextID    atomic.Int64
	pendingMu sync.Mutex
	pending   map[int64]chan jsonrpcwire.JsonrpcWireFrame
	mailbox   *jsonrpcMailbox
	closed    chan struct{}
	closeOnce sync.Once
}

func NewJSONRPC(stdio JSONRPCStdio) *JSONRPCConn {
	return NewJSONRPCTransport(&jsonrpcStdioTransport{
		JSONRPCStdio: stdio,
		lines:        bufio.NewReader(stdio.Out),
	})
}

func NewJSONRPCTransport(transport jsonrpcwire.JSONRPCTransport) (conn *JSONRPCConn) {
	conn = &JSONRPCConn{
		transport: transport,
		pending:   make(map[int64]chan jsonrpcwire.JsonrpcWireFrame),
		mailbox:   newJSONRPCMailbox(),
		closed:    make(chan struct{}),
	}
	go conn.readLoop()
	go conn.mailbox.deliver()
	return conn
}

func (c *JSONRPCConn) readLoop() {
	defer c.teardown()
	for {
		msg, err := c.transport.Recv()
		if err != nil {
			c.mailbox.finish()
			return
		}
		if !c.route(msg) {
			return
		}
	}
}

func (c *JSONRPCConn) route(msg []byte) bool {
	var wire jsonrpcwire.JsonrpcWireFrame
	if json.Unmarshal(msg, &wire) != nil {
		return true
	}
	if wire.Method == "" && wire.ID != nil {
		c.dispatchResponse(wire)
		return true
	}
	if c.mailbox.push(jsonrpcwire.JSONRPCFrame{ID: wire.ID, Method: wire.Method, Params: wire.Params}) {
		return true
	}
	if err := c.transport.Close(); err != nil && !errors.Is(err, os.ErrClosed) {
		slog.Warn("jsonrpc: close after mailbox overflow", "err", err)
	}
	return false
}

func (c *JSONRPCConn) dispatchResponse(wire jsonrpcwire.JsonrpcWireFrame) {
	var id int64
	if err := json.Unmarshal(wire.ID, &id); err != nil {
		return
	}
	c.pendingMu.Lock()
	reply, ok := c.pending[id]
	delete(c.pending, id)
	c.pendingMu.Unlock()
	if ok {
		reply <- wire
	}
}

func (c *JSONRPCConn) teardown() {
	c.closeOnce.Do(func() { close(c.closed) })
}

func (c *JSONRPCConn) Frames() <-chan jsonrpcwire.JSONRPCFrame { return c.mailbox.out }

func (c *JSONRPCConn) Overflowed() bool { return c.mailbox.overflowed() }

func (c *JSONRPCConn) Call(
	ctx context.Context,
	method string,
	params any,
) (
	result json.RawMessage,
	err error,
) {
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, jsonrpcCallTimeout)
		defer cancel()
	}
	id := c.nextID.Add(1)
	request, err := json.Marshal(struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int64  `json:"id"`
		Method  string `json:"method"`
		Params  any    `json:"params"`
	}{jsonrpcVersion, id, method, params})
	if err != nil {
		return nil, fmt.Errorf("jsonrpc: marshal params for %s: %w", method, err)
	}
	reply := make(chan jsonrpcwire.JsonrpcWireFrame, 1)
	if !c.register(id, reply) {
		return nil, errJSONRPCClosed
	}
	if err := c.write(request); err != nil {
		c.unregister(id)
		return nil, fmt.Errorf("jsonrpc: write %s: %w", method, err)
	}
	return c.await(ctx, method, id, reply)
}

func (c *JSONRPCConn) register(
	id int64,
	reply chan jsonrpcwire.JsonrpcWireFrame,
) bool {
	c.pendingMu.Lock()
	defer c.pendingMu.Unlock()
	select {
	case <-c.closed:
		return false
	default:
	}
	c.pending[id] = reply
	return true
}

func (c *JSONRPCConn) unregister(id int64) {
	c.pendingMu.Lock()
	defer c.pendingMu.Unlock()
	delete(c.pending, id)
}

func (c *JSONRPCConn) await(
	ctx context.Context,
	method string,
	id int64,
	reply chan jsonrpcwire.JsonrpcWireFrame,
) (
	result json.RawMessage,
	err error,
) {
	select {
	case wire := <-reply:
		return jsonrpcCallResult(method, wire)
	case <-ctx.Done():
		c.unregister(id)
		return jsonrpcSettled(method, reply, fmt.Errorf("jsonrpc: %s: %w", method, ctx.Err()))
	case <-c.closed:
		return jsonrpcSettled(method, reply, errJSONRPCClosed)
	}
}

func jsonrpcSettled(
	method string,
	reply chan jsonrpcwire.JsonrpcWireFrame,
	fallback error,
) (
	result json.RawMessage,
	err error,
) {
	select {
	case wire := <-reply:
		return jsonrpcCallResult(method, wire)
	default:
		return nil, fallback
	}
}

func jsonrpcCallResult(
	method string,
	wire jsonrpcwire.JsonrpcWireFrame,
) (
	result json.RawMessage,
	err error,
) {
	if wire.Error != nil {
		return nil, &jsonrpcwire.JSONRPCCallError{
			Method:  method,
			Code:    wire.Error.Code,
			Message: wire.Error.Message,
			Detail:  jsonrpcwire.JsonrpcErrorDetail(wire.Error.Data),
		}
	}
	return wire.Result, nil
}

func (c *JSONRPCConn) Notify(
	method string,
	params any,
) error {
	msg, err := json.Marshal(struct {
		JSONRPC string `json:"jsonrpc"`
		Method  string `json:"method"`
		Params  any    `json:"params"`
	}{jsonrpcVersion, method, params})
	if err != nil {
		return fmt.Errorf("jsonrpc: marshal params for %s: %w", method, err)
	}
	return c.write(msg)
}

func (c *JSONRPCConn) Reply(
	id json.RawMessage,
	result json.RawMessage,
) error {
	msg, err := json.Marshal(struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      json.RawMessage `json:"id"`
		Result  json.RawMessage `json:"result"`
	}{jsonrpcVersion, id, result})
	if err != nil {
		return fmt.Errorf("jsonrpc: marshal reply: %w", err)
	}
	return c.write(msg)
}

func (c *JSONRPCConn) ReplyError(
	id json.RawMessage,
	code int,
	message string,
) error {
	msg, err := json.Marshal(struct {
		JSONRPC string                       `json:"jsonrpc"`
		ID      json.RawMessage              `json:"id"`
		Error   jsonrpcwire.JsonrpcWireError `json:"error"`
	}{jsonrpcVersion, id, jsonrpcwire.JsonrpcWireError{Code: code, Message: message}})
	if err != nil {
		return fmt.Errorf("jsonrpc: marshal error reply: %w", err)
	}
	return c.write(msg)
}

func (c *JSONRPCConn) write(msg []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return c.transport.Send(msg)
}

func (c *JSONRPCConn) Close() error {
	c.mailbox.abandon()
	err := c.transport.Close()
	c.teardown()
	return err
}
