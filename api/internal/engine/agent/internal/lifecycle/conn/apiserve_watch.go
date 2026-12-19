package conn

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
)

type ApiserveWatch interface {
	Exit(
		runnerID string,
		onExit func(lost string),
	) bool
}

type apiserveWatch struct {
	conns *live.RunnerConns
}

func NewApiserveWatch(
	conns *live.RunnerConns,
) ApiserveWatch {
	return &apiserveWatch{conns: conns}
}

func (w *apiserveWatch) Exit(
	runnerID string,
	onExit func(lost string),
) bool {
	conn, ok := w.conns.Get(runnerID)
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
