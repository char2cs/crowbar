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
	every time.Duration
	pong  time.Duration
	write time.Duration
}

func New(
	ping time.Duration,
	pong time.Duration,
	write time.Duration,
) Keepalive {
	return Keepalive{every: ping, pong: pong, write: write}
}

func Default() Keepalive {
	return New(defaultPing, defaultPong, defaultWrite)
}

func (k Keepalive) Arm(
	conn *websocket.Conn,
) (
	err error,
) {
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(k.pong))
	})
	return conn.SetReadDeadline(time.Now().Add(k.pong))
}

func (k Keepalive) WriteTimeout() (window time.Duration) {
	return k.write
}

func (k Keepalive) Pings(
	conn Pinger,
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
	conn Pinger,
	done <-chan struct{},
) {
	ticker := time.NewTicker(k.every)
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
	conn Pinger,
) (
	sent bool,
) {
	return conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(k.write)) == nil
}
