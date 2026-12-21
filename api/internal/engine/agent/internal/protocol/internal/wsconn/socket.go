package wsconn

import (
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	wsconnWriteTimeout = 10 * time.Second
	wsconnPingEvery    = 20 * time.Second
	wsconnPongWait     = 30 * time.Second
)

type socket struct {
	ws        *websocket.Conn
	writeMu   sync.Mutex
	done      chan struct{}
	closeOnce sync.Once
	closeErr  error
}

func newWsconnTransport(ws *websocket.Conn) (transport *socket) {
	transport = &socket{ws: ws, done: make(chan struct{})}
	ws.SetPongHandler(func(string) error {
		return ws.SetReadDeadline(time.Now().Add(wsconnPongWait))
	})
	go transport.ping()
	return transport
}

func (c *socket) ping() {
	tick := time.NewTicker(wsconnPingEvery)
	defer tick.Stop()
	for c.awaitTick(tick.C) && c.pingPeer() {
	}
}

func (c *socket) awaitTick(ticks <-chan time.Time) bool {
	select {
	case <-c.done:
		return false
	case <-ticks:
		return true
	}
}

func (c *socket) pingPeer() bool {
	deadline := time.Now().Add(wsconnWriteTimeout)
	return c.ws.WriteControl(websocket.PingMessage, nil, deadline) == nil
}

func (c *socket) Send(msg []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if err := c.ws.SetWriteDeadline(time.Now().Add(wsconnWriteTimeout)); err != nil {
		return fmt.Errorf("wsconn: write deadline: %w", err)
	}
	if err := c.ws.WriteMessage(websocket.TextMessage, msg); err != nil {
		return fmt.Errorf("wsconn: write: %w", err)
	}
	return nil
}

func (c *socket) Recv() (
	msg []byte,
	err error,
) {
	for {
		kind, payload, readErr := c.readMessage()
		if readErr != nil {
			return nil, readErr
		}
		if kind == websocket.TextMessage {
			return payload, nil
		}
	}
}

func (c *socket) readMessage() (
	kind int,
	msg []byte,
	err error,
) {
	if err = c.ws.SetReadDeadline(time.Now().Add(wsconnPongWait)); err != nil {
		return 0, nil, fmt.Errorf("wsconn: read deadline: %w", err)
	}
	kind, msg, err = c.ws.ReadMessage()
	if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
		return 0, nil, fmt.Errorf("wsconn: closed: %w", io.EOF)
	}
	if err != nil {
		return 0, nil, fmt.Errorf("wsconn: read: %w", err)
	}
	return kind, msg, nil
}

func (c *socket) Close() error {
	c.closeOnce.Do(c.shutdown)
	return c.closeErr
}

func (c *socket) shutdown() {
	close(c.done)
	frame := websocket.FormatCloseMessage(websocket.CloseNormalClosure, "")
	err := c.ws.WriteControl(websocket.CloseMessage, frame, time.Now().Add(wsconnWriteTimeout))
	if closeErr := c.ws.Close(); closeErr != nil && err == nil {
		err = closeErr
	}
	if err != nil && !errors.Is(err, websocket.ErrCloseSent) {
		c.closeErr = fmt.Errorf("wsconn: close: %w", err)
	}
}
