package rpc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/gorilla/websocket"
)

var ErrConnClosed = errors.New("hermes: connection closed")

type Conn struct {
	WebSocket *websocket.Conn
	writeMu   sync.Mutex
	pendingMu sync.Mutex
	pending   map[string]chan Frame
	nextID    int
	closed    chan struct{}
	closeOnce sync.Once
}

func NewConn(ws *websocket.Conn) *Conn {
	return &Conn{WebSocket: ws, pending: map[string]chan Frame{}, closed: make(chan struct{})}
}

func (c *Conn) write(f Frame) error {
	f.JSONRPC = JsonRPCVersion
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if err := c.WebSocket.WriteJSON(f); err != nil {
		return fmt.Errorf("write frame: %w", err)
	}
	return nil
}

func (c *Conn) Respond(
	id json.RawMessage,
	outcome Reply,
) error {
	if outcome.Fail != nil {
		return c.write(Frame{ID: id, Error: outcome.Fail})
	}
	result, err := json.Marshal(outcome.Result)
	if err != nil {
		return fmt.Errorf("encode result: %w", err)
	}
	return c.write(Frame{ID: id, Result: result})
}

func (c *Conn) Notify(
	method string,
	params any,
) error {
	encoded, err := json.Marshal(params)
	if err != nil {
		return fmt.Errorf("encode %s: %w", method, err)
	}
	return c.write(Frame{Method: method, Params: encoded})
}

func (c *Conn) Request(
	ctx context.Context,
	method string,
	build func(id string) any,
) error {
	id, answers := c.register()
	defer c.forget(id)
	encoded, err := json.Marshal(build(id))
	if err != nil {
		return fmt.Errorf("encode %s: %w", method, err)
	}
	quoted, err := json.Marshal(id)
	if err != nil {
		return fmt.Errorf("encode id: %w", err)
	}
	if err = c.write(Frame{ID: quoted, Method: method, Params: encoded}); err != nil {
		return err
	}
	select {
	case <-answers:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-c.closed:
		return ErrConnClosed
	}
}

func (c *Conn) register() (
	id string,
	answers chan Frame,
) {
	c.pendingMu.Lock()
	defer c.pendingMu.Unlock()
	c.nextID++
	id = fmt.Sprintf("srv-%d", c.nextID)
	answers = make(chan Frame, 1)
	c.pending[id] = answers
	return id, answers
}

func (c *Conn) forget(id string) {
	c.pendingMu.Lock()
	defer c.pendingMu.Unlock()
	delete(c.pending, id)
}

func (c *Conn) Resolve(f Frame) {
	var id string
	if json.Unmarshal(f.ID, &id) != nil {
		return
	}
	c.pendingMu.Lock()
	answers, waiting := c.pending[id]
	c.pendingMu.Unlock()
	if !waiting {
		return
	}
	select {
	case answers <- f:
	default:
	}
}

func (c *Conn) Close() {
	c.closeOnce.Do(func() {
		close(c.closed)
		if err := c.WebSocket.Close(); err != nil {
			slog.Debug("hermes fake: close connection", "err", err)
		}
	})
}
