package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type RunnerConns = thread.LiveConns[*protocol.APIConn, *descriptor.Descriptor]
