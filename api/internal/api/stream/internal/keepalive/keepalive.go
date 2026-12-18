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

type Keepalive interface {
	Arm(conn *websocket.Conn) (err error)
	Pings(conn Pinger, done <-chan struct{}) (stopped <-chan struct{})
	WriteTimeout() (window time.Duration)
}

type timing struct {
	every time.Duration
	pong  time.Duration
	write time.Duration
}

func New(
	ping time.Duration,
	pong time.Duration,
	write time.Duration,
) Keepalive {
	return timing{every: ping, pong: pong, write: write}
}

func Default() Keepalive {
	return New(defaultPing, defaultPong, defaultWrite)
}

func (k timing) Arm(
	conn *websocket.Conn,
) (
	err error,
) {
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(k.pong))
	})
	return conn.SetReadDeadline(time.Now().Add(k.pong))
}

func (k timing) WriteTimeout() (window time.Duration) {
	return k.write
}

func (k timing) Pings(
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

func (k timing) pingUntil(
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

func (k timing) ping(
	conn Pinger,
) (
	sent bool,
) {
	return conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(k.write)) == nil
}
