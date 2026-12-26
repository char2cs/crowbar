package fork

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	runnerdep "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type Deps struct {
	Terminal  terminal.Host
	Conns     registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
	Live      table.Table[runnerexit.Exit]
	Exits     runnerdep.Exits
	Abandon   func(ctx context.Context, runnerID string, site environment.Paths)
	Teardown  func(ctx context.Context, threadID, runnerID, terminalSessionID string, cause error) error
	Push      func(ctx context.Context, runnerID, sessionID, cwd, text string) (usedSessionID string, ok bool, err error)
	WatchConn func(runnerID string, onExit func(lost string)) bool
	Losses    runnerdep.Losses
}
