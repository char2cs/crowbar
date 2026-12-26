package startup

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type Start interface {
	Start(
		ctx context.Context,
		runnerID string,
		d *spawn.AliasDescriptor,
		tctx template.Values,
	) (
		conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
		connCtx context.Context,
		err error,
	)
}
