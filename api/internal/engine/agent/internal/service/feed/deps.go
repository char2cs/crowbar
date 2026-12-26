package feed

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed/access"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/handoff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/telemetry"
)

type Deps struct {
	Threads   store.Threads
	Streaming access.Streaming
	Reading   access.Reading
	Telemetry telemetry.Telemetry
	Handoff   handoff.Handoff
	Surface   capability.Telemetry
}
