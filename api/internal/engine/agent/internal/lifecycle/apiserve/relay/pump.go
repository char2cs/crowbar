package relay

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

type Pump interface {
	Run(
		ctx context.Context,
		runnerID string,
		providerID string,
		conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	)
}
