package internal

import (
	"errors"
	"log/slog"
	"net"
	"net/http"
	"sync"
)

type silentConns struct {
	mu      sync.Mutex
	waiting map[net.Conn]struct{}
	closed  bool
}

func watchSilent(
	server *http.Server,
) (
	conns *silentConns,
) {
	conns = &silentConns{waiting: map[net.Conn]struct{}{}}
	server.ConnState = conns.observe
	return conns
}

func (c *silentConns) Close() {
	c.mu.Lock()
	waiting := c.waiting
	c.waiting, c.closed = nil, true
	c.mu.Unlock()
	for conn := range waiting {
		endSilent(conn)
	}
}

func (c *silentConns) observe(
	conn net.Conn,
	state http.ConnState,
) {
	if c.keeps(conn, state) {
		return
	}
	endSilent(conn)
}

func (c *silentConns) keeps(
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

func endSilent(
	conn net.Conn,
) {
	if err := conn.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		slog.Warn("internal: close a silent connection", "err", err)
	}
}
