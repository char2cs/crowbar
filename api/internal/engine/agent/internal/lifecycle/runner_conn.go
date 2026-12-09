package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type RunnerConn = thread.LiveConn[*protocol.APIConn, *spawn.AliasDescriptor]
