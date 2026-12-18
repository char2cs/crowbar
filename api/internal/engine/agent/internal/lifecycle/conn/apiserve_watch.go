package conn

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
)

type ApiserveWatch struct {
	Conns *live.RunnerConns
}

func NewApiserveWatch(
	conns *live.RunnerConns,
) *ApiserveWatch {
	return &ApiserveWatch{Conns: conns}
}

func (w *ApiserveWatch) Exit(
	runnerID string,
	onExit func(lost string),
) bool {
	conn, ok := w.Conns.Get(runnerID)
	if !ok {
		return false
	}
	go func() {
		<-conn.Gone()
		if conn.Detached() {
			return
		}
		onExit(conn.LostReason())
	}()
	return true
}
