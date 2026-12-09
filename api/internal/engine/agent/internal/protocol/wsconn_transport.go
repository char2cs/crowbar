package protocol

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

type WsconnTransport struct {
	socket    *websocket.Conn
	writeMu   sync.Mutex
	done      chan struct{}
	closeOnce sync.Once
	closeErr  error
}

func newWsconnTransport(socket *websocket.Conn) (transport *WsconnTransport) {
	transport = &WsconnTransport{socket: socket, done: make(chan struct{})}
	socket.SetPongHandler(func(string) error {
		return socket.SetReadDeadline(time.Now().Add(wsconnPongWait))
	})
	go transport.ping()
	return transport
}

func (c *WsconnTransport) ping() {
	tick := time.NewTicker(wsconnPingEvery)
	defer tick.Stop()
	for c.awaitTick(tick.C) && c.pingPeer() {
	}
}

func (c *WsconnTransport) awaitTick(ticks <-chan time.Time) bool {
	select {
	case <-c.done:
		return false
	case <-ticks:
		return true
	}
}

func (c *WsconnTransport) pingPeer() bool {
	deadline := time.Now().Add(wsconnWriteTimeout)
	return c.socket.WriteControl(websocket.PingMessage, nil, deadline) == nil
}

func (c *WsconnTransport) Send(msg []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if err := c.socket.SetWriteDeadline(time.Now().Add(wsconnWriteTimeout)); err != nil {
		return fmt.Errorf("wsconn: write deadline: %w", err)
	}
	if err := c.socket.WriteMessage(websocket.TextMessage, msg); err != nil {
		return fmt.Errorf("wsconn: write: %w", err)
	}
	return nil
}

func (c *WsconnTransport) Recv() (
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

func (c *WsconnTransport) readMessage() (
	kind int,
	msg []byte,
	err error,
) {
	if err = c.socket.SetReadDeadline(time.Now().Add(wsconnPongWait)); err != nil {
		return 0, nil, fmt.Errorf("wsconn: read deadline: %w", err)
	}
	kind, msg, err = c.socket.ReadMessage()
	if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
		return 0, nil, fmt.Errorf("wsconn: closed: %w", io.EOF)
	}
	if err != nil {
		return 0, nil, fmt.Errorf("wsconn: read: %w", err)
	}
	return kind, msg, nil
}

func (c *WsconnTransport) Close() error {
	c.closeOnce.Do(c.shutdown)
	return c.closeErr
}

func (c *WsconnTransport) shutdown() {
	close(c.done)
	frame := websocket.FormatCloseMessage(websocket.CloseNormalClosure, "")
	err := c.socket.WriteControl(websocket.CloseMessage, frame, time.Now().Add(wsconnWriteTimeout))
	if closeErr := c.socket.Close(); closeErr != nil && err == nil {
		err = closeErr
	}
	if err != nil && !errors.Is(err, websocket.ErrCloseSent) {
		c.closeErr = fmt.Errorf("wsconn: close: %w", err)
	}
}
