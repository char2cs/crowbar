package browser

import (
	"log/slog"
	"time"

	"github.com/gorilla/websocket"
)

type keepalive struct {
	ping time.Duration
	pong time.Duration
}

func (k keepalive) arm(conn *websocket.Conn) {
	if err := k.extend(conn); err != nil {
		slog.Debug("browser: arm the peer read deadline", "err", err)
	}
	conn.SetPongHandler(func(string) error {
		return k.extend(conn)
	})
}

func (k keepalive) extend(conn *websocket.Conn) error {
	return conn.SetReadDeadline(time.Now().Add(k.pong))
}

func (k keepalive) pings(
	conn *websocket.Conn,
	stop <-chan struct{},
) {
	ticker := time.NewTicker(k.ping)
	defer ticker.Stop()
	for {
		if !pingRound(conn, stop, ticker.C) {
			return
		}
	}
}

func pingRound(
	conn *websocket.Conn,
	stop <-chan struct{},
	tick <-chan time.Time,
) (
	alive bool,
) {
	select {
	case <-stop:
		return false
	case <-tick:
		return writePing(conn)
	}
}

func writePing(conn *websocket.Conn) (sent bool) {
	deadline := time.Now().Add(writeTimeout)
	return conn.WriteControl(websocket.PingMessage, nil, deadline) == nil
}
