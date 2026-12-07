package thread

import (
	"log/slog"
	"sync"
)

type LiveConns[D LiveDriver, A any] struct {
	byRunner sync.Map
}

func NewLiveConns[D LiveDriver, A any]() *LiveConns[D, A] {
	return &LiveConns[D, A]{}
}

func (r *LiveConns[D, A]) Set(
	runnerID string,
	conn *LiveConn[D, A],
) {
	r.byRunner.Store(runnerID, conn)
}

func (r *LiveConns[D, A]) Get(
	runnerID string,
) (
	conn *LiveConn[D, A],
	ok bool,
) {
	stored, found := r.byRunner.Load(runnerID)
	if !found {
		return nil, false
	}
	conn, ok = stored.(*LiveConn[D, A])
	return conn, ok
}

func (r *LiveConns[D, A]) Drop(
	runnerID string,
) {
	stored, found := r.byRunner.LoadAndDelete(runnerID)
	if !found {
		return
	}
	conn, ok := stored.(*LiveConn[D, A])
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

func (r *LiveConns[D, A]) CloseAll() {
	r.byRunner.Range(r.detachAndDrop)
}

func (r *LiveConns[D, A]) detachAndDrop(
	id any,
	stored any,
) bool {
	if conn, ok := stored.(*LiveConn[D, A]); ok {
		conn.Detach()
	}
	if runnerID, ok := id.(string); ok {
		r.Drop(runnerID)
	}
	return true
}
