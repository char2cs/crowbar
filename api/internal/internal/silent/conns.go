package silent

import (
	"errors"
	"log/slog"
	"net"
	"net/http"
	"sync"
)

type Conns struct {
	mu      sync.Mutex
	waiting map[net.Conn]struct{}
	closed  bool
}

func Watch(
	server *http.Server,
) (
	conns *Conns,
) {
	conns = &Conns{waiting: map[net.Conn]struct{}{}}
	server.ConnState = conns.observe
	return conns
}

func (c *Conns) Close() {
	c.mu.Lock()
	waiting := c.waiting
	c.waiting, c.closed = nil, true
	c.mu.Unlock()
	for conn := range waiting {
		end(conn)
	}
}

func (c *Conns) observe(
	conn net.Conn,
	state http.ConnState,
) {
	if c.keeps(conn, state) {
		return
	}
	end(conn)
}

func (c *Conns) keeps(
	conn net.Conn,
	state http.ConnState,
) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if state != http.StateNew {
		delete(c.waiting, conn)
		return true
	}
	if c.closed {
		return false
	}
	c.waiting[conn] = struct{}{}
	return true
}

func end(
	conn net.Conn,
) {
	if err := conn.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		slog.Warn("silent: close connection", "err", err)
	}
}
