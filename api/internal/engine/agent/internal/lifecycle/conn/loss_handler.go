package conn

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

type LossHandler interface {
	Lost(
		ctx context.Context,
		conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
		runnerID string,
	)
}
