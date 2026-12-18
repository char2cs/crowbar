package keepalive

import (
	"time"

	"github.com/gorilla/websocket"

	"github.com/char2cs/crowbar/api/internal/core/safego"
)

const (
	defaultPing  = 30 * time.Second
	defaultPong  = 60 * time.Second
	defaultWrite = 10 * time.Second
	pingTask     = "stream.keepalive"
)

type Keepalive struct {
	Ping  time.Duration
	Pong  time.Duration
	Write time.Duration
}

func DefaultKeepalive() Keepalive {
	return Keepalive{Ping: defaultPing, Pong: defaultPong, Write: defaultWrite}
}

func (k Keepalive) Arm(
	conn *websocket.Conn,
) (
	err error,
) {
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(k.Pong))
	})
	return conn.SetReadDeadline(time.Now().Add(k.Pong))
}

func (k Keepalive) Pings(
	conn KeepalivePinger,
	done <-chan struct{},
) (
	stopped <-chan struct{},
) {
	finished := make(chan struct{})
	safego.Go(pingTask, func() {
		defer close(finished)
		k.pingUntil(conn, done)
	})
	return finished
}

func (k Keepalive) pingUntil(
	conn KeepalivePinger,
	done <-chan struct{},
) {
	ticker := time.NewTicker(k.Ping)
	defer ticker.Stop()
	for tick(ticker.C, done) && k.ping(conn) {
	}
}

func tick(
	ticks <-chan time.Time,
	done <-chan struct{},
) (
	ticked bool,
) {
	select {
	case <-done:
		return false
	case <-ticks:
		return true
	}
}

func (k Keepalive) ping(
	conn KeepalivePinger,
) (
	sent bool,
) {
	return conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(k.Write)) == nil
}
