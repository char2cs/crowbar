package registry

import (
	"log/slog"
	"sync"
)

type tracking[C Conn] struct {
	byRunner sync.Map
}

func (r *tracking[C]) Set(
	runnerID string,
	conn C,
) {
	r.byRunner.Store(runnerID, conn)
}

func (r *tracking[C]) Get(
	runnerID string,
) (
	conn C,
	ok bool,
) {
	stored, found := r.byRunner.Load(runnerID)
	if !found {
		return conn, false
	}
	conn, ok = stored.(C)
	return conn, ok
}

func (r *tracking[C]) Drop(
	runnerID string,
) {
	stored, found := r.byRunner.LoadAndDelete(runnerID)
	if !found {
		return
	}
	conn, ok := stored.(C)
	if !ok {
		return
	}
	if err := conn.Retire(); err != nil {
		slog.Warn("thread: close the api connection", "runner_id", runnerID, "err", err)
	}
}

func (r *tracking[C]) CloseAll() {
	r.byRunner.Range(r.detachAndDrop)
}

func (r *tracking[C]) detachAndDrop(
	id any,
	stored any,
) bool {
	if conn, ok := stored.(C); ok {
		conn.Detach()
	}
	if runnerID, ok := id.(string); ok {
		r.Drop(runnerID)
	}
	return true
}
