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

type Conn struct {
	transport jsonrpcwire.Transport
	writeMu   sync.Mutex
	nextID    atomic.Int64
	pendingMu sync.Mutex
	pending   map[int64]chan jsonrpcwire.WireFrame
	mailbox   *jsonrpcMailbox
	closed    chan struct{}
	closeOnce sync.Once
}

func New(stdio Stdio) *Conn {
	return NewTransport(&jsonrpcStdioTransport{
		Stdio: stdio,
		lines: bufio.NewReader(stdio.Out),
	})
}

func NewTransport(transport jsonrpcwire.Transport) (conn *Conn) {
	conn = &Conn{
		transport: transport,
		pending:   make(map[int64]chan jsonrpcwire.WireFrame),
		mailbox:   newJSONRPCMailbox(),
		closed:    make(chan struct{}),
	}
	go conn.readLoop()
	go conn.mailbox.deliver()
	return conn
}

func (c *Conn) readLoop() {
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

func (c *Conn) route(msg []byte) bool {
	var wire jsonrpcwire.WireFrame
	if json.Unmarshal(msg, &wire) != nil {
		return true
	}
	if wire.Method == "" && wire.ID != nil {
		c.dispatchResponse(wire)
		return true
	}
	if c.mailbox.push(jsonrpcwire.Frame{ID: wire.ID, Method: wire.Method, Params: wire.Params}) {
		return true
	}
	if err := c.transport.Close(); err != nil && !errors.Is(err, os.ErrClosed) {
		slog.Warn("jsonrpc: close after mailbox overflow", "err", err)
	}
	return false
}

func (c *Conn) dispatchResponse(wire jsonrpcwire.WireFrame) {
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

func (c *Conn) teardown() {
	c.closeOnce.Do(func() { close(c.closed) })
}

func (c *Conn) Frames() <-chan jsonrpcwire.Frame { return c.mailbox.out }

func (c *Conn) Overflowed() bool { return c.mailbox.overflowed() }

func (c *Conn) Call(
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
	reply := make(chan jsonrpcwire.WireFrame, 1)
	if !c.register(id, reply) {
		return nil, errJSONRPCClosed
	}
	if err := c.write(request); err != nil {
		c.unregister(id)
		return nil, fmt.Errorf("jsonrpc: write %s: %w", method, err)
	}
	return c.await(ctx, method, id, reply)
}

func (c *Conn) register(
	id int64,
	reply chan jsonrpcwire.WireFrame,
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

func (c *Conn) unregister(id int64) {
	c.pendingMu.Lock()
	defer c.pendingMu.Unlock()
	delete(c.pending, id)
}

func (c *Conn) await(
	ctx context.Context,
	method string,
	id int64,
	reply chan jsonrpcwire.WireFrame,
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
	reply chan jsonrpcwire.WireFrame,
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
	wire jsonrpcwire.WireFrame,
) (
	result json.RawMessage,
	err error,
) {
	if wire.Error != nil {
		return nil, &jsonrpcwire.CallError{
			Method:  method,
			Code:    wire.Error.Code,
			Message: wire.Error.Message,
			Detail:  jsonrpcwire.ErrorDetail(wire.Error.Data),
		}
	}
	return wire.Result, nil
}

func (c *Conn) Notify(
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

func (c *Conn) Reply(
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

func (c *Conn) ReplyError(
	id json.RawMessage,
	code int,
	message string,
) error {
	msg, err := json.Marshal(struct {
		JSONRPC string                `json:"jsonrpc"`
		ID      json.RawMessage       `json:"id"`
		Error   jsonrpcwire.WireError `json:"error"`
	}{jsonrpcVersion, id, jsonrpcwire.WireError{Code: code, Message: message}})
	if err != nil {
		return fmt.Errorf("jsonrpc: marshal error reply: %w", err)
	}
	return c.write(msg)
}

func (c *Conn) write(msg []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return c.transport.Send(msg)
}

func (c *Conn) Close() error {
	c.mailbox.abandon()
	err := c.transport.Close()
	c.teardown()
	return err
}
