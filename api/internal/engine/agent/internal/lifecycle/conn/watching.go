package conn

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
)

type watching struct {
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
}

func NewApiserveWatch(
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
) ApiserveWatch {
	return &watching{conns: conns}
}

func (w *watching) Exit(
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
