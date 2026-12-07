package auth

import (
	"log/slog"
	"net"
	"sync"
)

type Conns struct {
	mu    sync.Mutex
	conns map[string]map[*trackedConn]struct{}
}

func NewConns() *Conns {
	return &Conns{conns: map[string]map[*trackedConn]struct{}{}}
}

func (r *Conns) Disconnect(
	clientID string,
) {
	r.mu.Lock()
	held := r.conns[clientID]
	delete(r.conns, clientID)
	r.mu.Unlock()
	for conn := range held {
		if err := conn.Close(); err != nil {
			slog.Debug("auth: disconnect a revoked client's stream", "client", clientID, "err", err)
		}
	}
}

func (r *Conns) track(
	clientID string,
	conn net.Conn,
) (tracked *trackedConn) {
	tracked = &trackedConn{Conn: conn, owner: r, clientID: clientID}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.conns[clientID] == nil {
		r.conns[clientID] = map[*trackedConn]struct{}{}
	}
	r.conns[clientID][tracked] = struct{}{}
	return tracked
}

func (r *Conns) untrack(
	tracked *trackedConn,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	held := r.conns[tracked.clientID]
	delete(held, tracked)
	if len(held) == 0 {
		delete(r.conns, tracked.clientID)
	}
}
