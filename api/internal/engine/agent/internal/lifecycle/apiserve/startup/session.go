package startup

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

type Session interface {
	Establish(
		ctx context.Context,
		conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
		runnerID string,
		providerID string,
		tctx template.Values,
	) (
		sessionID string,
		err error,
	)
}
