package conn

import (
	"log/slog"
	"sync"
)

type Conns[D Driver, A any] struct {
	byRunner sync.Map
}

func NewConns[D Driver, A any]() *Conns[D, A] {
	return &Conns[D, A]{}
}

func (r *Conns[D, A]) Set(
	runnerID string,
	conn *Conn[D, A],
) {
	r.byRunner.Store(runnerID, conn)
}

func (r *Conns[D, A]) Get(
	runnerID string,
) (
	conn *Conn[D, A],
	ok bool,
) {
	stored, found := r.byRunner.Load(runnerID)
	if !found {
		return nil, false
	}
	conn, ok = stored.(*Conn[D, A])
	return conn, ok
}

func (r *Conns[D, A]) Drop(
	runnerID string,
) {
	stored, found := r.byRunner.LoadAndDelete(runnerID)
	if !found {
		return
	}
	conn, ok := stored.(*Conn[D, A])
	if !ok {
		return
	}
	conn.cancel()
	if err := conn.Driver.Close(); err != nil {
		slog.Warn("thread: close the api connection", "runner_id", runnerID, "err", err)
	}
	conn.kill()
	close(conn.gone)
}

func (r *Conns[D, A]) CloseAll() {
	r.byRunner.Range(r.detachAndDrop)
}

func (r *Conns[D, A]) detachAndDrop(
	id any,
	stored any,
) bool {
	if conn, ok := stored.(*Conn[D, A]); ok {
		conn.Detach()
	}
	if runnerID, ok := id.(string); ok {
		r.Drop(runnerID)
	}
	return true
}
