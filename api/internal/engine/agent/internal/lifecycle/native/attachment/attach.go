package attachment

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type Attach interface {
	Attach(
		ctx context.Context,
		runner model.Runner,
		onExit func(int, string),
	) error

	Fork(
		ctx context.Context,
		runner model.Runner,
		conn *link.Conn[protocol.Conn, *spawn.AliasDescriptor],
		tctx template.Values,
		argv []string,
		onExit func(int, string),
	) error
}
